package service

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/model/facade/category"
	"github.com/cloudwego/biz-demo/gomall/app/facade/infra/rpc"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/product"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
)

type CategoryService struct {
	ctx context.Context
	c   *app.RequestContext
}

func NewCategoryService(ctx context.Context, c *app.RequestContext) *CategoryService {
	return &CategoryService{ctx, c}
}

func (s *CategoryService) Category(req *category.CategoryReq) (map[string]interface{}, error) {
	resp, err := rpc.ProductClient.ListProducts(s.ctx, &product.ListProductsReq{CategoryName: req.Category})
	if err != nil {
		return nil, err
	}
	return utils.H{
		"title": "Category",
		"items": resp.Products,
	}, nil
}
