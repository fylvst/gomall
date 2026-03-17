package converter

import (
	"github.com/cloudwego/biz-demo/gomall/app/order/biz/model"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/cart"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/order"
)

func ConvertVo2DTO(o model.Order) order.Order {
	items := make([]*order.OrderItem, 0, len(o.OrderItems))
	for _, item := range o.OrderItems {
		items = append(items, &order.OrderItem{
			Item: &cart.CartItem{ProductId: item.ProductId, Quantity: item.Quantity, ShopId: item.ShopId},
			Cost: item.Cost,
		})
	}
	return order.Order{
		OrderItems:   items,
		OrderId:      o.OrderId,
		UserId:       o.UserId,
		UserCurrency: o.UserCurrency,
		Address: &order.Address{
			Street:   o.Consignee.Street,
			District: o.Consignee.District,
			City:     o.Consignee.City,
			Province: o.Consignee.Province,
			ZipCode:  o.Consignee.ZipCode,
		},
		Email:     o.Consignee.Email,
		State:     model.OrderStateString(o.OrderState),
		CreatedAt: int32(o.CreatedAt.Unix()),
	}
}
