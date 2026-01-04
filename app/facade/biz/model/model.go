package model

import (
	"github.com/cloudwego/hertz/pkg/app"
	"net/http"
)

type AlipayNotifyReq struct {
	NotifyTime string `form:"notify_time"`
	NotifyType string `form:"notify_type"`
	NotifyID   string `form:"notify_id"`
	SignType   string `form:"sign_type"`
	Sign       string `form:"sign"`

	TradeNo       string `form:"trade_no"`
	OutTradeNo    string `form:"out_trade_no"`
	TradeStatus   string `form:"trade_status"`
	TotalAmount   string `form:"total_amount"`
	ReceiptAmount string `form:"receipt_amount"`
	AppId         string `form:"app_id"`
	SellerId      string `form:"seller_id"`
}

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
