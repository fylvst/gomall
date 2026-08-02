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

func (p *ProductService) SearchProducts(req *product2.SearchProductsReq) ([]*product.SearchedProduct, int64, error) {
	resp, err := rpc.ProductClient.SearchProducts(p.ctx, &product.SearchProductsReq{
		Page:     req.Page,
		PageSize: req.PageSize,
		Query:    req.Q,
		Name:     req.Name,
		Brand:    req.Brand,
		MinPrice: req.MinPrice,
		MaxPrice: req.MaxPrice,
	})
	if err != nil {
		return nil, 0, err
	}
	return resp.Results, resp.Total, nil
}

func (p *ProductService) CreateProduct(req *product2.AddProductReq) (string, error) {
	resp, err := rpc.ProductClient.Add(p.ctx, &product.AddProductReq{
		Title:       req.Title,
		Description: req.Description,
		Brand:       req.Brand,
		Images:      req.Images,
		Price:       req.Price,
		Rating:      req.Rating,
		ReviewCount: req.ReviewCount,
		TopReview:   req.TopReview,
		Features:    req.Features,
		Categories:  req.Categories,
	})
	if err != nil {
		return "", err
	}
	return resp.ProductId, nil
}

func (p *ProductService) ListProducts(req *product2.ListProductsReq) ([]*product.Product, int64, error) {
	resp, err := rpc.ProductClient.ListProducts(p.ctx, &product.ListProductsReq{
		Page:         req.Page,
		PageSize:     req.PageSize,
		CategoryName: req.Category})
	if err != nil {
		return nil, 0, err
	}
	return resp.Products, resp.Total, nil
}
