package middleware

import (
	"context"
	"net/http"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/novanexus/novanexus/pkg/errcode"
)

// APIResponse is the unified HTTP response body.
type APIResponse struct {
	Code int32       `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

// Success writes a success response.
func Success(ctx context.Context, c *app.RequestContext, data interface{}) {
	c.JSON(http.StatusOK, &APIResponse{
		Code: errcode.Success,
		Msg:  "ok",
		Data: data,
	})
}

// Error writes an error response. The HTTP status is always 200;
// the business error code is communicated in the response body.
func Error(ctx context.Context, c *app.RequestContext, code int32, msg string) {
	c.JSON(http.StatusOK, &APIResponse{
		Code: code,
		Msg:  msg,
	})
}
