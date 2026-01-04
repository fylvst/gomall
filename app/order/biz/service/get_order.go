package service

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/order/biz/converter"
	"github.com/cloudwego/biz-demo/gomall/app/order/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/order/biz/model"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/order"
)

type GetOrderService struct {
	ctx context.Context
}

func NewGetOrderService(ctx context.Context) *GetOrderService {
	return &GetOrderService{ctx: ctx}
}

func (s *GetOrderService) GetByCheckoutId(req *order.GetOrderReq) (resp *order.GetOrderResp, err error) {
	o, err := model.GetOrderByCheckoutId(mysql.DB, s.ctx, req.CheckoutId)
	if err != nil {
		return nil, err
	}
	orderDto := converter.ConvertVo2DTO(*o)
	resp = &order.GetOrderResp{
		Order: &orderDto,
	}
	return resp, nil
}

func (s *GetOrderService) GetByOrderId(req *order.GetOrderByIdReq) (resp *order.GetOrderByIdResp, err error) {
	o, err := model.GetOrder(mysql.DB, s.ctx, req.OrderId)
	if err != nil {
		return nil, err
	}
	orderDto := converter.ConvertVo2DTO(*o)
	resp = &order.GetOrderByIdResp{
		Order: &orderDto,
	}
	return resp, nil
}
