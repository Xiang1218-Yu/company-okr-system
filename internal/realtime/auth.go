package realtime

import (
	"net/http"

	"go.uber.org/zap"

	"company-okr-system/internal/service"
)

// SessionCookieName 浏览器登录后写入的会话 Cookie 名；WebSocket 握手时由浏览器自动携带。
const SessionCookieName = "okr_session"

// ServeWSAuth 处理需要登录态的 WebSocket 握手：
//   - 从 okr_session Cookie 读取会话令牌（浏览器同源握手会自动携带）；
//   - 解析校验 JWT，匿名 / 无效一律拒绝（401），绝不升级连接；
//   - 校验通过后以该用户的所属组织 orgID 建立连接，使 Hub 仅投递同组织事件。
//
// 浏览器无法在 WebSocket 握手上设置 Authorization 头，故采用 HttpOnly Cookie 方案
// （登录成功时由 AuthHandler 写入）；不读 query 参数，避免令牌泄露到访问日志/Referer。
func (h *Hub) ServeWSAuth(w http.ResponseWriter, r *http.Request, jwt service.JWTIssuer) {
	c, err := r.Cookie(SessionCookieName)
	if err != nil || c.Value == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	p, err := jwt.Parse(c.Value)
	if err != nil || p == nil || p.OrgID == "" {
		h.log.Warn("ws auth rejected", zap.Error(err))
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	h.ServeWS(w, r, p.OrgID)
}
