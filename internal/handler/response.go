package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"company-okr-system/internal/service"
)

// APIResponse 统一响应结构。
type APIResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ok 成功响应。
func ok(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, APIResponse{Code: 0, Message: "ok", Data: data})
}

// created 201 创建成功。
func created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, APIResponse{Code: 0, Message: "created", Data: data})
}

// fail 根据领域错误映射 HTTP 状态码。
func fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		c.JSON(http.StatusNotFound, APIResponse{Code: 404, Message: err.Error()})
	case errors.Is(err, service.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, APIResponse{Code: 400, Message: err.Error()})
	case errors.Is(err, service.ErrEmailExists):
		c.JSON(http.StatusConflict, APIResponse{Code: 409, Message: err.Error()})
	case errors.Is(err, service.ErrInvalidCredential):
		c.JSON(http.StatusUnauthorized, APIResponse{Code: 401, Message: err.Error()})
	case errors.Is(err, service.ErrPermissionDenied):
		c.JSON(http.StatusForbidden, APIResponse{Code: 403, Message: err.Error()})
	case errors.Is(err, service.ErrOrgNotFound):
		c.JSON(http.StatusBadRequest, APIResponse{Code: 400, Message: err.Error()})
	case errors.Is(err, service.ErrInvalidObjectiveParent):
		c.JSON(http.StatusBadRequest, APIResponse{Code: 400, Message: err.Error()})
	case errors.Is(err, service.ErrCrossPeriodParent):
		c.JSON(http.StatusBadRequest, APIResponse{Code: 400, Message: err.Error()})
	case errors.Is(err, service.ErrAlreadyLiked):
		c.JSON(http.StatusConflict, APIResponse{Code: 409, Message: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, APIResponse{Code: 500, Message: err.Error()})
	}
}

// bad 便捷返回 400。
func bad(c *gin.Context, msg string) {
	c.JSON(http.StatusBadRequest, APIResponse{Code: 400, Message: msg})
}
