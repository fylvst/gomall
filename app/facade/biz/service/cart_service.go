package service

import (
	"context"
	"errors"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/model/facade/cart"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/model/facade/common"
	"github.com/cloudwego/biz-demo/gomall/app/facade/infra/rpc"
	"github.com/cloudwego/biz-demo/gomall/app/facade/utils"
	cart1 "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/cart"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/product"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/user"
	"github.com/cloudwego/hertz/pkg/app"
	utils1 "github.com/cloudwego/hertz/pkg/common/utils"
	"strconv"
)

type CartService struct {
	ctx context.Context
	c   *app.RequestContext
}

func NewCartService(ctx context.Context, c *app.RequestContext) *CartService {
	return &CartService{ctx: ctx, c: c}
}

func (s *CartService) AddCartItem(req *cart.AddCartReq) (*common.Empty, error) {
	userId := utils.GetUserIdFromCtx(s.ctx)
	_, err := rpc.CartClient.AddItem(s.ctx, &cart1.AddItemReq{
		UserId: userId,
		Item:   &cart1.CartItem{ProductId: req.ProductId, Quantity: req.ProductNum},
	})
	if err != nil {
		return nil, err
	}
	return &common.Empty{}, nil
}

func (s *CartService) GetCart(req *common.Empty) (map[string]interface{}, error) {
	userId := utils.GetUserIdFromCtx(s.ctx)
	if userId == 0 {
		return nil, errors.New("userId is empty")
	}
	resp, err := rpc.CartClient.GetCart(s.ctx, &cart1.GetCartReq{UserId: userId})
	if err != nil {
		return nil, err
	}
	cart := resp.Cart
	items := make([]map[string]any, 0)
	total := float32(0)
	for _, item := range cart.Items {
		productResp, err := rpc.ProductClient.GetProduct(s.ctx, &product.GetProductReq{Id: item.ProductId})
		if err != nil {
			return nil, err
		}
		if productResp.Product == nil {
			continue
		}
		p := productResp.Product
		items = append(items, map[string]any{
			"title":  p.Title,
			"desc":   p.Description,
			"images": p.Images,
			"price":  strconv.FormatFloat(float64(p.Price), 'f', 2, 64),
			"qty":    strconv.Itoa(int(item.Quantity)),
		})
		total += float32(item.Quantity) * p.Price
	}
	return utils1.H{
		"title": "Cart",
		"items": items,
		"total": strconv.FormatFloat(float64(total), 'f', 2, 64),
	}, nil
}

func (s *CartService) ClearCart(req *common.Empty) (*common.Empty, error) {
	userId := utils.GetUserIdFromCtx(s.ctx)
	if userId == 0 {
		return nil, errors.New("userId is empty")
	}
	_, err := rpc.CartClient.EmptyCart(s.ctx, &cart1.EmptyCartReq{UserId: userId})
	if err != nil {
		return nil, err
	}
	return &common.Empty{}, nil
}

func (s *CartService) ListRegion(c *cart.ListRegionReq) (map[string]any, error) {
	resp, err := rpc.UserClient.GetRegion(s.ctx, &user.GetRegionReq{RegionType: c.RegionType, ParentId: c.ParentId})
	if err != nil {
		return nil, err
	}
	return utils1.H{
		"regions": resp.Regions,
	}, nil
}
