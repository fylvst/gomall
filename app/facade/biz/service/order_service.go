package service

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/model"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/model/facade/common"
	"github.com/cloudwego/biz-demo/gomall/app/facade/infra/rpc"
	facadeutils "github.com/cloudwego/biz-demo/gomall/app/facade/utils"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/order"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/product"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"time"
)

type OrderService struct {
	ctx context.Context
	c   *app.RequestContext
}

func NewOrderService(ctx context.Context, c *app.RequestContext) *OrderService {
	return &OrderService{ctx, c}
}

func (s *OrderService) ListOrder(req *common.Empty) (map[string]any, error) {
	userId := facadeutils.GetUserIdFromCtx(s.ctx)
	resp, err := rpc.OrderClient.ListOrder(s.ctx, &order.ListOrderReq{UserId: userId})
	if err != nil {
		return nil, err
	}
	orders := []*model.Order{}
	if resp == nil || len(resp.Orders) == 0 {
		return utils.H{
			"title":  "order",
			"orders": orders,
		}, nil
	}
	for _, o := range resp.Orders {
		items := []model.OrderItem{}
		var total float32
		for _, item := range o.OrderItems {
			total += item.Cost
			productId := item.Item.ProductId
			productResp, err := rpc.ProductClient.GetProduct(s.ctx, &product.GetProductReq{Id: productId})
			if err != nil {
				return nil, err
			}
			if productResp.Product == nil {
				continue
			}
			product := productResp.Product
			items = append(items, model.OrderItem{
				ProductId:   productId,
				ProductName: product.Name,
				Picture:     product.Picture,
				Qty:         uint32(item.Item.Quantity),
				Cost:        item.Cost,
			})
		}
		timeObj := time.Unix(int64(o.CreatedAt), 0)
		order := &model.Order{
			Consignee: model.Consignee{
				Email:         o.Email,
				StreetAddress: o.Address.StreetAddress,
				City:          o.Address.City,
				State:         o.Address.State,
				Country:       o.Address.Country,
				ZipCode:       o.Address.ZipCode,
			},
			OrderId:     o.OrderId,
			CreatedDate: timeObj.Format("2006-01-02 15:04:05"),
			Items:       items,
			Cost:        total,
		}
		orders = append(orders, order)
	}
	return utils.H{
		"title":  "order",
		"orders": orders,
	}, nil
}
