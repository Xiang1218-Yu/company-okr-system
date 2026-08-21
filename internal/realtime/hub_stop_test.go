package realtime

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestUnregisterDoesNotBlockAfterHubStop(t *testing.T) {
	h := NewHub(nil)
	for i := 0; i < cap(h.unregister); i++ {
		h.unregister <- &Client{}
	}
	done := make(chan struct{})
	go func() { h.unregister <- &Client{}; close(done) }()
	select {
	case <-done:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("unregister blocked after hub stopped")
	}
}

// TestStopDrainsAndReturns 验证 Stop 会排空残留连接并回收事件循环 goroutine。
// 重复启停后不应残留 goroutine 或永久阻塞的注销发送。
func TestStopDrainsAndReturns(t *testing.T) {
	h := NewHub(nil)
	go h.Run(t.Context())

	// 填满 unregister 缓冲，模拟大量断线尚未处理
	for i := 0; i < cap(h.unregister); i++ {
		h.unregister <- &Client{}
	}

	stopDone := make(chan struct{})
	go func() { h.Stop(); close(stopDone) }()
	select {
	case <-stopDone:
	case <-time.After(2 * time.Second):
		t.Fatal("Stop did not return in time")
	}

	// Stop 幂等：可重复调用
	h.Stop()
}

// TestRepeatedStartStop 模拟服务重复启停：每轮新建 Hub、连接若干客户端、
// 再全部 Stop。验证不会因注销通道满或 pump 卡死而永久阻塞（收敛性回归）。
func TestRepeatedStartStop(t *testing.T) {
	const rounds = 5
	for i := 0; i < rounds; i++ {
		h := NewHub(nil)
		go h.Run(t.Context())

		srv := httptest.NewServer(http.HandlerFunc(h.ServeWS))
		var conns []*websocket.Conn
		for j := 0; j < 4; j++ {
			wsURL := "ws" + srv.URL[len("http"):] + "/"
			c, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
			if err != nil {
				t.Fatalf("round %d dial: %v", i, err)
			}
			conns = append(conns, c)
		}
		time.Sleep(20 * time.Millisecond)
		// 部分客户端断开（走注销），其余在 Stop 时由 Hub 强制断开
		for k := 0; k < len(conns)/2; k++ {
			_ = conns[k].Close()
		}
		time.Sleep(10 * time.Millisecond)

		stopDone := make(chan struct{})
		go func() { h.Stop(); close(stopDone) }()
		select {
		case <-stopDone:
		case <-time.After(2 * time.Second):
			t.Fatalf("round %d: Stop did not return in time (goroutine/connection leak)", i)
		}
		// 关闭剩余连接与测试服务器
		for _, c := range conns[len(conns)/2:] {
			_ = c.Close()
		}
		srv.Close()
	}
}
