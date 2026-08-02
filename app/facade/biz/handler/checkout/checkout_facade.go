// Copyright 2024 CloudWeGo Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package checkout

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/checkout"
	"net/http"
	"strconv"
	"time"

	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/model"
	checkout1 "github.com/cloudwego/biz-demo/gomall/app/facade/biz/model/facade/checkout"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/service"
	"github.com/cloudwego/biz-demo/gomall/app/facade/infra/rpc"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/adaptor"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/smartwalle/alipay/v3"
)

func Checkout(ctx context.Context, c *app.RequestContext) {
	var err error
	req := &checkout1.CheckoutReq{}
	bindStart := time.Now()
	err = c.BindAndValidate(req)
	klog.Infof("checkout bind+validate cost=%s", time.Since(bindStart))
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

func FlashSale(ctx context.Context, c *app.RequestContext) {
	var err error
	req := &checkout1.FlashSaleReq{}
	bindStart := time.Now()
	err = c.BindAndValidate(req)
	klog.Infof("flashsale bind+validate cost=%s", time.Since(bindStart))
	if err != nil {
		model.SendResponse(c, err.Error(), nil)
		return
	}

	svcStart := time.Now()
	resp, err := service.NewCheckoutService(ctx, c).FlashSale(req)
	klog.Infof("flashsale service cost=%s", time.Since(svcStart))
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
		noti, err := client.DecodeNotification(ctx, values)
		if err != nil {
			klog.Errorf("decode notification error:%s", err.Error())
			c.JSON(http.StatusBadRequest, nil)
			return
		}

		amount, err := strconv.ParseFloat(noti.TotalAmount, 32)
		orderId, err := strconv.ParseInt(noti.OutTradeNo, 10, 64)
		rpc.CheckoutClient.HandlePaymentNotification(ctx, &checkout.PaymentNotificationRequest{
			OrderId:     orderId,
			TradeNo:     noti.TradeNo,
			Amount:      float32(amount),
			TradeStatus: string(noti.TradeStatus),
		})

		alipay.ACKNotification(adaptor.GetCompatResponseWriter(&c.Response))
	}
}
