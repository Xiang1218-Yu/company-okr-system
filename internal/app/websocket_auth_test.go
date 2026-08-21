package app

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"company-okr-system/internal/models"
	"company-okr-system/internal/realtime"
	"company-okr-system/internal/service"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

type websocketTestJWT struct{}

func (websocketTestJWT) Issue(string, string, string, string) (string, error) { return "", nil }

func (websocketTestJWT) Parse(token string) (*service.Principal, error) {
	if token != "session-a" {
		return nil, errors.New("invalid test session")
	}
	return &service.Principal{UserID: "user-a", OrgID: "org-a", Role: models.RoleMember}, nil
}

// TestWebSocketRequiresSessionButAcceptsBrowserSessionCookie verifies the browser
// handshake cannot subscribe anonymously and still works with the login session cookie.
func TestWebSocketRequiresSessionButAcceptsBrowserSessionCookie(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	hub := realtime.NewHub(zap.NewNop())
	go hub.Run(ctx)

	server := httptest.NewServer(NewRouter(RouterDeps{Hub: hub, JWT: websocketTestJWT{}}))
	defer server.Close()
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"

	anonymous, response, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err == nil {
		_ = anonymous.Close()
		t.Fatal("anonymous websocket handshake unexpectedly succeeded")
	}
	if response == nil || response.StatusCode != http.StatusUnauthorized {
		status := 0
		if response != nil {
			status = response.StatusCode
		}
		t.Fatalf("anonymous websocket status = %d, want %d", status, http.StatusUnauthorized)
	}

	headers := http.Header{}
	headers.Add("Cookie", (&http.Cookie{Name: "okr_session", Value: "session-a"}).String())
	authenticated, response, err := websocket.DefaultDialer.Dial(wsURL, headers)
	if err != nil {
		status := 0
		if response != nil {
			status = response.StatusCode
		}
		t.Fatalf("websocket handshake with browser session failed (status %d): %v", status, err)
	}
	_ = authenticated.Close()
}
