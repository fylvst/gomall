package service

import (
	"context"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/order/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/order/biz/model"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/order"
	"github.com/cloudwego/kitex/pkg/klog"
)

type CancelOrderService struct {
	ctx context.Context
} // NewCancelOrderService new CancelOrderService
func NewCancelOrderService(ctx context.Context) *CancelOrderService {
	return &CancelOrderService{ctx: ctx}
}

func (s *CancelOrderService) Run(req *order.CancelOrderReq) (resp *order.CancelOrderResp, err error) {
	if req.CheckoutId == "" {
		err = fmt.Errorf("order_id is empty")
	}
	o, err := model.GetOrderByCheckoutId(mysql.DB, s.ctx, req.CheckoutId)
	if err != nil {
		klog.Errorf("Get order err:%v", err)
		return nil, err
	}
	if o == nil {
		err = fmt.Errorf("order:%s not exists", req.CheckoutId)
	}
	err = model.CancelOrder(mysql.DB, s.ctx, req.CheckoutId)

	if err != nil {
		klog.Errorf("cancel order faild %s", err)
		return nil, err
	}
	return &order.CancelOrderResp{}, nil
}
