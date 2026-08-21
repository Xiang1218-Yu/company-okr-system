package handler

import (
	"net/http"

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

// sessionCookieMaxAge 浏览器会话 cookie 有效期，与 JWT 过期对齐。
const sessionCookieMaxAge = 7 * 24 * 3600

// setSessionCookie 把 token 写入 okr_session cookie。WebSocket 握手无法自定义
// 请求头，浏览器依赖该 cookie 携带会话；API 请求仍可用 Authorization 头。
func setSessionCookie(c *gin.Context, token string) {
	// HttpOnly 阻止 JS 读取，降低 XSS 窃取；SameSite=Lax 允许顶层导航携带。
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   sessionCookieMaxAge,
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
