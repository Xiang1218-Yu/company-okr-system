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
	OrgID       string    `json:"-"`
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
}

// NewHub 创建 Hub。
func NewHub(log *zap.Logger) *Hub {
	return &Hub{
		log:        log,
		clients:    make(map[*Client]struct{}),
		register:   make(chan *Client, 16),
		unregister: make(chan *Client, 16),
		broadcast:  make(chan Event, 256),
	}
}

// Run 启动事件循环。
func (h *Hub) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case c := <-h.register:
			h.mu.Lock()
			h.clients[c] = struct{}{}
			h.mu.Unlock()
			h.log.Info("ws client registered", zap.Int("clients", h.count()))
		case c := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[c]; ok {
				delete(h.clients, c)
				close(c.send)
			}
			h.mu.Unlock()
		case ev := <-h.broadcast:
			// 组织隔离：仅投递给同组织的客户端。ev.OrgID 为空时属于
			// 上下文缺失（不应发生），fail-closed 不投递任何客户端，
			// 避免跨租户泄露。
			if ev.OrgID == "" {
				h.log.Warn("realtime event missing org context, dropped", zap.String("type", ev.Type), zap.String("ref_id", ev.RefID))
				continue
			}
			data, err := json.Marshal(ev)
			if err != nil {
				continue
			}
			h.mu.RLock()
			for c := range h.clients {
				if c.orgID != ev.OrgID {
					continue
				}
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

// Client 单个 WebSocket 连接。
type Client struct {
	hub   *Hub
	conn  *websocket.Conn
	orgID string
	send  chan []byte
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
func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request, orgID string) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.log.Warn("ws upgrade failed", zap.Error(err))
		return
	}
	c := &Client{hub: h, conn: conn, orgID: orgID, send: make(chan []byte, bufSize)}
	h.register <- c

	go c.writePump()
	go c.readPump()
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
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
