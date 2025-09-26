package checkout

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/model"
	checkout1 "github.com/cloudwego/biz-demo/gomall/app/facade/biz/model/facade/checkout"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/model/facade/common"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/service"
	"github.com/cloudwego/hertz/pkg/app"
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

func CheckoutResult(ctx context.Context, c *app.RequestContext) {
	var err error
	req := &common.Empty{}
	err = c.BindAndValidate(req)
	if err != nil {
		model.SendResponse(c, err.Error(), nil)
		return
	}
	resp, err := service.NewCheckoutService(ctx, c).CheckoutResult(req)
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
