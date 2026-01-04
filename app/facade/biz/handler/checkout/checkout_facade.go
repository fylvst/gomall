package checkout

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/model"
	checkout1 "github.com/cloudwego/biz-demo/gomall/app/facade/biz/model/facade/checkout"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/service"
	"github.com/cloudwego/biz-demo/gomall/app/facade/infra/rpc"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/checkout"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/adaptor"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/smartwalle/alipay/v3"
	"net/http"
	"strconv"
)

func Checkout(ctx context.Context, c *app.RequestContext) {
	var err error
	req := &checkout1.CheckoutReq{}
	err = c.BindAndValidate(req)
	if err != nil {
		model.SendResponse(c, err.Error(), nil)
		return
	}
	resp, err := service.NewCheckoutService(ctx, c).Checkout(req)
	if err != nil {
		model.SendResponse(c, err.Error(), nil)
		return
	}
	model.SendResponse(c, "", resp)
}

func CheckoutWaiting(ctx context.Context, c *app.RequestContext) {
	var err error
	req := &checkout1.CheckoutReq{}
	err = c.BindAndValidate(req)
	if err != nil {
		model.SendResponse(c, err.Error(), nil)
		return
	}
	resp, err := service.NewCheckoutService(ctx, c).CheckoutWaiting(req)
	if err != nil {
		model.SendResponse(c, err.Error(), nil)
		return
	}
	model.SendResponse(c, "", resp)
}

func NotifyHandler(client *alipay.Client) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		values := make(map[string][]string)
		c.BindForm(&values)
		// 2. 解码并验签（官方 SDK 内部已 VerifySign）
		noti, err := client.DecodeNotification(values)
		if err != nil {
			// 验签失败 / 参数非法
			klog.Errorf("decode notification error:%s", err.Error())
			c.JSON(http.StatusBadRequest, nil)
			return
		}

		amount, err := strconv.ParseFloat(noti.TotalAmount, 32)
		rpc.CheckoutClient.HandlePaymentNotification(ctx, &checkout.PaymentNotificationRequest{
			CheckoutId:  noti.OutTradeNo,
			TradeNo:     noti.TradeNo,
			Amount:      float32(amount),
			TradeStatus: string(noti.TradeStatus),
		})

		// 4. 确认收到通知（必须返回 success）
		alipay.ACKNotification(adaptor.GetCompatResponseWriter(&c.Response))
	}
}
