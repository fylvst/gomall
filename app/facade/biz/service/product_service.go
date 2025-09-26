package service

import (
	"context"
	product2 "github.com/cloudwego/biz-demo/gomall/app/facade/biz/model/facade/product"
	"github.com/cloudwego/biz-demo/gomall/app/facade/infra/rpc"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/product"
	"github.com/cloudwego/hertz/pkg/app"
)

type ProductService struct {
	ctx            context.Context
	requestContext *app.RequestContext
}

func NewProductService(ctx context.Context, requestContext *app.RequestContext) *ProductService {
	return &ProductService{ctx: ctx, requestContext: requestContext}
}

func (p *ProductService) GetProduct(req *product2.ProductReq) (*product.Product, error) {
	res, err := rpc.ProductClient.GetProduct(p.ctx, &product.GetProductReq{
		Id: req.Id,
	})
	if err != nil {
		return nil, err
	}
	return res.Product, nil
}

func (p *ProductService) SearchProducts(req *product2.SearchProductsReq) ([]*product.Product, error) {
	resp, err := rpc.ProductClient.SearchProducts(p.ctx, &product.SearchProductsReq{
		Query: req.Q,
	})
	if err != nil {
		return nil, err
	}
	return resp.Results, nil
}
