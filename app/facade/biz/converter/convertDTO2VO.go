package converter

import (
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/model/facade"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/order"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/product"
	"strconv"
	"strings"
)

func ConvertProductDTO2VO(p *product.Product) *facade.Product {
	res := &facade.Product{
		Id:          p.Id,
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		Picture:     p.Picture,
		Categories:  p.Categories,
	}
	return res
}

func convertAddress2String(a *order.Address) string {
	sb := strings.Builder{}
	sb.WriteString(a.Country + "-" + a.City + "-" + a.State + "-" + a.StreetAddress)
	sb.WriteString(": 邮政编码：" + string(a.ZipCode))
	return sb.String()
}

func ConvertOrderDTO2VO(o *order.Order) *facade.Order {
	items := make([]*facade.CartItem, 0)
	price := float32(0)
	for _, v := range o.OrderItems {
		item := &facade.CartItem{
			ProductId: v.Item.ProductId,
			Quantity:  v.Item.Quantity,
		}
		price += v.Cost
		items = append(items, item)
	}
	id, _ := strconv.Atoi(o.OrderId)
	res := &facade.Order{
		Id:              uint32(id),
		UserId:          uint32(o.UserId),
		ShippingAddress: convertAddress2String(o.Address),
		Items:           items,
		CreatedAt:       int64(o.CreatedAt),
		TotalPrice:      price,
	}
	return res
}
