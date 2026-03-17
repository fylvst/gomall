package service

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/dal"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/model"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/product"
	"strconv"
)

type AddProductService struct {
	productUpdate *dal.ProductUpdate
}

func NewAddProductService(p *dal.ProductUpdate) *AddProductService {
	return &AddProductService{
		productUpdate: p,
	}
}

func (s *AddProductService) Run(ctx context.Context, req *product.AddProductReq) (resp *product.AddProductResp, err error) {
	id, err := s.productUpdate.Add(ctx, &model.Product{
		Title:       req.Title,
		Description: req.Description,
		Brand:       req.Brand,
		Images:      req.Images,
		Price:       req.Price,
		Rating:      req.Rating,
		ReviewCount: int(req.ReviewCount),
		TopReview:   req.TopReview,
		Features:    req.Features})
	if err != nil {
		return nil, err
	}
	//todo:create stock
	resp = &product.AddProductResp{
		strconv.Itoa(id),
	}
	return resp, nil
}
