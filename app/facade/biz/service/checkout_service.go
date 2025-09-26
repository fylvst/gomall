package service

import (
	"context"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/model/facade/checkout"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/model/facade/common"
	"github.com/cloudwego/biz-demo/gomall/app/facade/infra/rpc"
	facadeutils "github.com/cloudwego/biz-demo/gomall/app/facade/utils"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/cart"
	checkout2 "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/checkout"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/payment"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/product"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"strconv"
)

type CheckoutService struct {
	ctx context.Context
	c   *app.RequestContext
}

func NewCheckoutService(ctx context.Context, c *app.RequestContext) *CheckoutService {
	return &CheckoutService{ctx: ctx, c: c}
}

func (s *CheckoutService) Checkout(req *checkout.CheckoutReq) (map[string]any, error) {
	var items []map[string]string
	userId := facadeutils.GetUserIdFromCtx(s.ctx)
	carts, err := rpc.CartClient.GetCart(s.ctx, &cart.GetCartReq{UserId: userId})
	if err != nil {
		return nil, err
	}
	var total float32
	for _, v := range carts.Cart.Items {
		productResp, err := rpc.ProductClient.GetProduct(s.ctx, &product.GetProductReq{Id: v.ProductId})
		if err != nil {
			return nil, err
		}
		if productResp.Product == nil {
			continue
		}
		p := productResp.Product
		items = append(items, map[string]string{
			"Name":    p.Name,
			"Price":   fmt.Sprintf("%.2f", p.Price),
			"Picture": p.Picture,
			"Qty":     strconv.Itoa(int(v.Quantity)),
		})
		total += float32(v.Quantity) * p.Price
	}
	return utils.H{
		"title":    "checkout",
		"items":    items,
		"cart_num": len(items),
		"total":    total,
	}, nil
}

func (s *CheckoutService) CheckoutWaiting(req *checkout.CheckoutReq) (map[string]any, error) {
	userId := facadeutils.GetUserIdFromCtx(s.ctx)
	checkoutResp, err := rpc.CheckoutClient.Checkout(s.ctx, &checkout2.CheckoutReq{
		UserId:    userId,
		Firstname: req.Firstname,
		Lastname:  req.Lastname,
		Email:     req.Email,
		Address: &checkout2.Address{
			Country: req.Country, State: req.Province, City: req.City, StreetAddress: req.Street, ZipCode: req.Zipcode,
		},
		CreditCard: &payment.CreditCardInfo{
			CreditCardNumber:          req.CardNum,
			CreditCardCvv:             req.Cvv,
			CreditCardExpirationMonth: req.ExpirationMonth,
			CreditCardExpirationYear:  req.ExpirationYear,
		},
	})
	if err != nil {
		return nil, err
	}
	return utils.H{
		"title":          "checkoutwaiting",
		"order_id":       checkoutResp.OrderId,
		"transaction_id": checkoutResp.TransactionId,
	}, nil
}

func (s *CheckoutService) CheckoutResult(req *common.Empty) (map[string]any, error) {
	return utils.H{}, nil
}
