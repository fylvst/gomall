package model

import (
	"github.com/cloudwego/hertz/pkg/app"
	"net/http"
)

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// SendResponse pack response
func SendResponse(c *app.RequestContext, msg string, data interface{}) {
	if msg != "" {
		c.JSON(http.StatusOK, Response{
			Code:    http.StatusOK,
			Message: msg,
			Data:    data,
		})
	} else {
		c.JSON(http.StatusOK, Response{
			Code: http.StatusOK,
			Data: data,
		})
	}

}

func UnAuthorized(c *app.RequestContext, err string) {
	c.JSON(http.StatusUnauthorized, Response{
		Code:    http.StatusUnauthorized,
		Message: err,
	})
}
