package service

import "errors"

// 领域错误，供 handler 映射 HTTP 状态码。
var (
	ErrNotFound     = errors.New("not found")
	ErrInvalidInput = errors.New("invalid input")
	ErrAlreadyLiked = errors.New("already liked")
	ErrNotLiked     = errors.New("not liked")
	// ErrOrgNotFound 注册时邮箱域名未匹配到组织。
	ErrOrgNotFound            = errors.New("no organization matches the email domain")
	ErrInvalidObjectiveParent = errors.New("invalid objective parent")
)
