package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"company-okr-system/internal/middleware"
	"company-okr-system/internal/realtime"
	"company-okr-system/internal/service"
)

type AuthHandler struct {
	svc          *service.AuthService
	secureCookie bool // prod 环境下要求 HTTPS 才下发 Cookie
}

func NewAuthHandler(svc *service.AuthService, secureCookie bool) *AuthHandler {
	return &AuthHandler{svc: svc, secureCookie: secureCookie}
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
	h.setSessionCookie(c, token)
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
	h.setSessionCookie(c, token)
	ok(c, gin.H{"user": u, "token": token})
}

// setSessionCookie 下发 HttpOnly 会话 Cookie，供浏览器 WebSocket 握手自动携带。
// HttpOnly 阻止 JS 读取（XSS 盗取），SameSite=Lax 允许同源 WS 握手。
func (h *AuthHandler) setSessionCookie(c *gin.Context, token string) {
	if token == "" {
		return
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(realtime.SessionCookieName, token, 0, "/", "", h.secureCookie, true)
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
