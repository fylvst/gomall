package service

import (
	"context"
	"fmt"
	"github.com/cloudwego/kitex/pkg/klog"
	"strconv"

	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/model/facade/checkout"
	"github.com/cloudwego/biz-demo/gomall/app/facade/infra/rpc"
	facadeutils "github.com/cloudwego/biz-demo/gomall/app/facade/utils"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/cart"
	checkout2 "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/checkout"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/order"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/product"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
)

type CheckoutService struct {
	ctx context.Context
	c   *app.RequestContext
}

func NewCheckoutService(ctx context.Context, c *app.RequestContext) *CheckoutService {
	return &CheckoutService{ctx: ctx, c: c}
}

func (s *CheckoutService) Checkout(req *checkout.CheckoutReq) (map[string]any, error) {
	var items []map[string]any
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
		items = append(items, map[string]any{
			"Title":   p.Title,
			"Price":   fmt.Sprintf("%.2f", p.Price),
			"Picture": p.Images,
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
	zipCode, _ := strconv.Atoi(req.Zipcode)
	checkoutResp, err := rpc.CheckoutClient.Checkout(s.ctx, &checkout2.CheckoutReq{
		UserId: userId,
		Name:   req.Name,
		Email:  req.Email,
		Address: &order.Address{
			Street: req.Street, Province: req.Province, City: req.City, District: req.District, ZipCode: int32(zipCode),
		},
	})
	if err != nil {
		return nil, err
	}
	return utils.H{
		"title": "checkoutwaiting",
		"url":   checkoutResp.Url,
	}, nil
}

func (s *CheckoutService) FlashSale(req *checkout.FlashSaleReq) (map[string]any, error) {
	userId := facadeutils.GetUserIdFromCtx(s.ctx)
	zipCode, _ := strconv.Atoi(req.Zipcode)
	klog.Infof("Flastsale req:%+v", req)
	resp, err := rpc.CheckoutClient.FlashSale(s.ctx, &checkout2.FlashSaleReq{
		UserId:    userId,
		ProductId: req.ProductId,
		Email:     req.Email,
		Address: &order.Address{
			Street: req.Street, Province: req.Province, City: req.City, District: req.District, ZipCode: int32(zipCode),
		},
	})
	if err != nil {
		return nil, err
	}
	return utils.H{
		"result": resp.Result,
	}, nil
}
