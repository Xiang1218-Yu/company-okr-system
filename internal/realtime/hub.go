package realtime

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

// Event 推送给前端的事件结构。
type Event struct {
	Type        string    `json:"type"` // kr_update / comment / like / activity / weekly_summary
	RefID       string    `json:"ref_id"`
	Value       float64   `json:"value,omitempty"`
	ActorID     string    `json:"actor_id,omitempty"`
	MentionedID string    `json:"mentioned_id,omitempty"`
	Summary     string    `json:"summary,omitempty"`
	Timestamp   time.Time `json:"timestamp"`
}

// Hub 管理所有 WebSocket 客户端连接，广播事件。单一职责：连接管理与广播。
type Hub struct {
	log        *zap.Logger
	mu         sync.RWMutex
	clients    map[*Client]struct{}
	register   chan *Client
	unregister chan *Client
	broadcast  chan Event

	stop    chan struct{}  // Stop 关闭它，通知 Run 进入收尾；幂等
	stopped bool           // mu 保护，标记是否已 Stop
	wg      sync.WaitGroup // 跟踪 Run 及其衍生 goroutine
}

// NewHub 创建 Hub 并在后台启动事件循环 goroutine。
// 事件循环独立于 Run/ctx，仅在 Stop 时退出——这样即使 Hub“停止”
// （Run 未启动或已返回），unregister/register 仍有消费者，client pump
// 的注销发送不会永久阻塞（详见 notifier.go 顶部约定）。
func NewHub(log *zap.Logger) *Hub {
	h := &Hub{
		log:        log,
		clients:    make(map[*Client]struct{}),
		register:   make(chan *Client, 16),
		unregister: make(chan *Client, 16),
		broadcast:  make(chan Event, 256),
		stop:       make(chan struct{}),
	}
	h.wg.Add(1)
	go h.loop()
	return h
}

// Run 将 ctx 与 Hub 生命周期绑定：ctx 取消时触发 Stop。
// 事件循环本身由 NewHub 启动，此处不再重复启动。
func (h *Hub) Run(ctx context.Context) {
	select {
	case <-ctx.Done():
	case <-h.stop:
		return
	}
	h.Stop()
}

// loop 是后台事件循环。退出前排空残留消息并清理现存连接，
// 保证等待中的 client pump 不会因无人消费 unregister 而永久阻塞。
func (h *Hub) loop() {
	defer h.wg.Done()
	defer h.shutdown()

	for {
		select {
		case <-h.stop:
			return
		case c := <-h.register:
			h.mu.Lock()
			h.clients[c] = struct{}{}
			h.mu.Unlock()
			if h.log != nil {
				h.log.Info("ws client registered", zap.Int("clients", h.ClientCount()))
			}
		case c := <-h.unregister:
			h.removeClient(c)
		case ev := <-h.broadcast:
			data, err := json.Marshal(ev)
			if err != nil {
				continue
			}
			h.mu.RLock()
			for c := range h.clients {
				select {
				case c.send <- data:
				default:
					// 客户端缓冲已满，丢弃（断线由前端重连）
				}
			}
			h.mu.RUnlock()
		}
	}
}

// removeClient 从集合中移除客户端并关闭其 send 通道（仅一次）。
func (h *Hub) removeClient(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		close(c.send)
	}
}

// shutdown 在 Run 退出后清理：排空三个通道并强制断开所有现存连接。
// 这样即使 client pump 在 Hub 停止后才执行 unregister <- c，发送也不会永久阻塞。
func (h *Hub) shutdown() {
	// 排空未处理完的注册请求（这些连接尚未进入 clients，需补发注销以释放 pump）
drainRegister:
	for {
		select {
		case c := <-h.register:
			// 直接关闭未登记的客户端，触发其 pump 退出
			close(c.send)
			_ = c.conn.Close()
		default:
			break drainRegister
		}
	}
	// 排空未处理完的注销请求
drainUnregister:
	for {
		select {
		case c := <-h.unregister:
			h.removeClient(c)
		default:
			break drainUnregister
		}
	}
	// 丢弃残留广播事件
drainBroadcast:
	for {
		select {
		case <-h.broadcast:
		default:
			break drainBroadcast
		}
	}
	// 强制断开所有现存客户端，唤醒等待中的 readPump/writePump
	h.mu.Lock()
	for c := range h.clients {
		delete(h.clients, c)
		close(c.send)
		_ = c.conn.Close()
	}
	h.mu.Unlock()
}

// Stop 触发 Hub 停止。幂等：可安全多次调用。会等待 Run 收尾返回。
func (h *Hub) Stop() {
	h.mu.Lock()
	if h.stopped {
		h.mu.Unlock()
		return
	}
	h.stopped = true
	close(h.stop)
	h.mu.Unlock()
	h.wg.Wait()
}

// isStopped 返回 Hub 是否已停止（调用方持 mu 读取）。
func (h *Hub) isStopped() bool { return h.stopped }

// Publish 发布事件给所有订阅者。
func (h *Hub) Publish(ev Event) {
	select {
	case h.broadcast <- ev:
	default:
		h.log.Warn("broadcast channel full, event dropped")
	}
}

func (h *Hub) count() int {
	return len(h.clients)
}

// ClientCount returns a consistent snapshot for logs and health checks.
func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.count()
}

// Client 单个 WebSocket 连接。
type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
}

const (
	writeWait  = 10 * time.Second
	pingPeriod = 30 * time.Second
	bufSize    = 64
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // 开发环境允许跨域
	},
}

// ServeWS 处理 WebSocket 升级请求。
func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.log.Warn("ws upgrade failed", zap.Error(err))
		return
	}
	c := &Client{hub: h, conn: conn, send: make(chan []byte, bufSize)}

	// 注册采用非阻塞发送：Hub 已停止时直接丢弃新连接，避免永久阻塞。
	h.mu.RLock()
	stopped := h.isStopped()
	h.mu.RUnlock()
	if stopped {
		_ = conn.Close()
		return
	}
	select {
	case h.register <- c:
		go c.writePump()
		go c.readPump()
	default:
		// register 缓冲已满（极少见），拒绝该连接，由前端重连
		h.log.Warn("ws register channel full, rejecting client")
		_ = conn.Close()
	}
}

func (c *Client) readPump() {
	defer func() {
		// 注销采用非阻塞发送：Hub 停止后无人消费 unregister，
		// 若同步发送将永久阻塞。这里丢弃即可——Hub 关停时已统一清理。
		c.hub.mu.RLock()
		stopped := c.hub.isStopped()
		c.hub.mu.RUnlock()
		if stopped {
			_ = c.conn.Close()
			return
		}
		select {
		case c.hub.unregister <- c:
		default:
			// unregister 缓冲已满，放弃注销；Hub 收尾时会兜底清理
		}
		_ = c.conn.Close()
	}()
	c.conn.SetReadLimit(4096)
	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			break
		}
		// 忽略客户端消息（仅服务端推送）
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
		// 不在此注销：readPump 负责该客户端的 unregister。
	}()
	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
