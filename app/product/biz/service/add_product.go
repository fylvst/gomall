package service

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/dal"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/dal/es"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/model"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/product"
	"github.com/cloudwego/kitex/pkg/klog"
	"strconv"
)

type AddProductService struct {
	ctx context.Context
}

func NewAddProductService(ctx context.Context) *AddProductService {
	return &AddProductService{ctx: ctx}
}

func (s *AddProductService) Run(req *product.AddProductReq) (resp *product.AddProductResp, err error) {
	klog.Infof("AddProductService Req:%+v", req)
	id, err := dal.NewProductUpdate(s.ctx, mysql.DB, es.GetESClient()).Add(&model.Product{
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
