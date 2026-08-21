package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"company-okr-system/internal/middleware"
	"company-okr-system/internal/service"
)

type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

// sessionCookieName 为浏览器 WebSocket 握手所用的会话 cookie 名。
// 浏览器对同源 WebSocket 握手会自动携带该 cookie，使 /ws 能据此解析身份。
const sessionCookieName = "okr_session"

// sessionCookieMaxAge 与默认 JWT 寿命对齐。若实际 JWT 寿命更长，
// cookie 偏短仅导致 WS 更早重连重登；token 过期则握手 fail-closed（401），
// 不会造成跨租户泄露。
const sessionCookieMaxAge = 24 * time.Hour

// setSessionCookie 把登录 token 写入 HttpOnly cookie，供同源 WS 握手携带。
func setSessionCookie(c *gin.Context, token string) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(sessionCookieMaxAge.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

type registerReq struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	Name       string `json:"name"`
	Department string `json:"department"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bad(c, err.Error())
		return
	}
	u, token, err := h.svc.Register(c.Request.Context(), service.RegisterInput{
		Email: req.Email, Password: req.Password, Name: req.Name, Department: req.Department,
	})
	if err != nil {
		fail(c, err)
		return
	}
	setSessionCookie(c, token)
	created(c, gin.H{"user": u, "token": token})
}

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bad(c, err.Error())
		return
	}
	u, token, err := h.svc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		fail(c, err)
		return
	}
	setSessionCookie(c, token)
	ok(c, gin.H{"user": u, "token": token})
}

// Me 返回当前登录用户资料。
func (h *AuthHandler) Me(c *gin.Context) {
	p, found := middleware.CurrentUser(c)
	if !found {
		c.AbortWithStatusJSON(http.StatusUnauthorized, APIResponse{Code: 401, Message: "unauthorized"})
		return
	}
	u, err := h.svc.GetProfile(c.Request.Context(), p.UserID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, u)
}
