package service

import (
	"context"

	"github.com/cloudwego/biz-demo/gomall/app/order/biz/converter"
	"github.com/cloudwego/biz-demo/gomall/app/order/biz/model"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/order"
	"github.com/cloudwego/kitex/pkg/klog"
	"gorm.io/gorm"
)

type GetOrderService struct {
	db *gorm.DB
}

func NewGetOrderService(db *gorm.DB) *GetOrderService {
	return &GetOrderService{db: db}
}

func (s *GetOrderService) GetByOrderId(ctx context.Context, req *order.GetOrderReq) (resp *order.GetOrderResp, err error) {
	o, err := model.GetOrder(s.db, ctx, req.OrderId)
	if err != nil {
		return nil, convertOrderBizError(err)
	}
	orderDto := converter.ConvertVo2DTO(*o)
	resp = &order.GetOrderResp{Order: &orderDto}
	return resp, nil
}

func (s *GetOrderService) GetByOrderIdWithCheck(ctx context.Context, req *order.GetOrderByIdWithCheckReq) (resp *order.GetOrderResp, err error) {
	if req == nil || req.OrderId == 0 || req.UserId == 0 || req.ShopId == 0 {
		return nil, bizInvalidArgument("order_id, user_id and shop_id are required")
	}

	o, err := model.CheckOrderUserAndShop(s.db, ctx, req.OrderId, req.UserId, req.ShopId)
	if err != nil {
		klog.Errorf("CheckOrderUserAndShop.err:%v", err)
		return nil, convertOrderBizError(err)
	}
	orderDto := converter.ConvertVo2DTO(*o)
	return &order.GetOrderResp{Order: &orderDto}, nil
}

func (s *GetOrderService) ListOrder(ctx context.Context, req *order.ListOrderReq) (resp *order.ListOrderResp, err error) {
	if req == nil || req.UserId == 0 {
		return nil, bizInvalidArgument("user_id is required")
	}
	orders, total, err := model.ListOrder(s.db, ctx, req.UserId, int(req.Page), int(req.PageSize))
	if err != nil {
		klog.Errorf("model.ListOrder.err:%v", err)
		return nil, err
	}
	var list []*order.Order
	for _, v := range orders {
		o := converter.ConvertVo2DTO(v)
		list = append(list, &o)
	}
	resp = &order.ListOrderResp{
		Orders: list,
		Total:  total,
	}
	return
}

func (s *GetOrderService) ListOrderByUserAndShop(ctx context.Context, req *order.ListOrderByUserAndShopReq) (resp *order.ListOrderResp, err error) {
	if req == nil || req.UserId == 0 || req.ShopId == 0 {
		return nil, bizInvalidArgument("user_id and shop_id are required")
	}
	orders, total, err := model.ListOrderByUserAndShop(s.db, ctx, req.UserId, req.ShopId, int(req.Page), int(req.PageSize))
	if err != nil {
		klog.Errorf("model.ListOrderByUserAndShop.err:%v", err)
		return nil, err
	}
	list := make([]*order.Order, 0, len(orders))
	for _, v := range orders {
		o := converter.ConvertVo2DTO(v)
		list = append(list, &o)
	}
	return &order.ListOrderResp{Orders: list, Total: total}, nil
}
