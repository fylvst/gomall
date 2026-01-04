package service

import (
	"context"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/model"
	order1 "github.com/cloudwego/biz-demo/gomall/app/facade/biz/model/facade/order"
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

func (s *OrderService) ListOrder(req *order1.ListOrderReq) (map[string]any, error) {
	userId := facadeutils.GetUserIdFromCtx(s.ctx)
	resp, err := rpc.OrderClient.ListOrder(s.ctx, &order.ListOrderReq{UserId: userId, Page: req.Page, PageSize: req.PageSize})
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
				ProductId:    productId,
				ProductTitle: product.Title,
				Images:       product.Images,
				Qty:          uint32(item.Item.Quantity),
				Cost:         item.Cost,
			})
		}
		timeObj := time.Unix(int64(o.CreatedAt), 0)
		order := &model.Order{
			Consignee: model.Consignee{
				Email:    o.Email,
				Street:   o.Address.Street,
				City:     o.Address.City,
				District: o.Address.District,
				Province: o.Address.Province,
				ZipCode:  o.Address.ZipCode,
			},
			OrderState:  o.State,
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
		"total":  resp.Total,
	}, nil
}

func (s *OrderService) GetOrderByCheckoutId(checkoutId string) (*order.Order, error) {
	userId := facadeutils.GetUserIdFromCtx(s.ctx)
	resp, err := rpc.OrderClient.GetOrderByCheckoutId(s.ctx, &order.GetOrderReq{CheckoutId: checkoutId})
	if err != nil {
		return nil, err
	}
	if resp.Order.UserId != userId {
		return nil, fmt.Errorf("Authentication information error")
	}
	return resp.Order, nil
}

func (s *OrderService) GetOrderById(id string) (*order.Order, error) {
	userId := facadeutils.GetUserIdFromCtx(s.ctx)
	resp, err := rpc.OrderClient.GetOrderById(s.ctx, &order.GetOrderByIdReq{OrderId: id})
	if err != nil {
		return nil, err
	}
	if resp.Order.UserId != userId {
		return nil, fmt.Errorf("Authentication information error")
	}
	return resp.Order, nil
}
