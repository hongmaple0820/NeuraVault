package api

import "time"

// ErrorResponse API 错误响应
type ErrorResponse struct {
	Code      string      `json:"code"`
	Message   string      `json:"message"`
	Details   interface{} `json:"details,omitempty"`
	RequestID string      `json:"request_id,omitempty"`
	Timestamp int64       `json:"timestamp"`
}

// SuccessResponse API 成功响应
type SuccessResponse struct {
	Code      string      `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp int64       `json:"timestamp"`
}

// PageResponse 分页响应
type PageResponse struct {
	SuccessResponse
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
}

// NewSuccessResponse 创建成功响应
func NewSuccessResponse(code, message string, data interface{}) SuccessResponse {
	return SuccessResponse{
		Code:      code,
		Message:   message,
		Data:      data,
		Timestamp: time.Now().Unix(),
	}
}

// NewErrorResponse 创建错误响应
func NewErrorResponse(code, message string, details interface{}) ErrorResponse {
	return ErrorResponse{
		Code:      code,
		Message:   message,
		Details:   details,
		Timestamp: time.Now().Unix(),
	}
}

// NewPageResponse 创建分页响应
func NewPageResponse(code, message string, data interface{}, page, pageSize int, total int64) PageResponse {
	return PageResponse{
		SuccessResponse: NewSuccessResponse(code, message, data),
		Page:            page,
		PageSize:        pageSize,
		Total:           total,
	}
}
