package service

import (
	"context"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/dal"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/product"
)

type UpdateProductService struct {
	productUpdate *dal.ProductUpdate
}

func NewUpdateProductService(productUpdate *dal.ProductUpdate) *UpdateProductService {
	return &UpdateProductService{productUpdate: productUpdate}
}

func (s *UpdateProductService) Update(ctx context.Context, req *product.UpdateProductReq) (resp *product.UpdateProductResp, err error) {
	if req == nil {
		return nil, fmt.Errorf("request is nil")
	}
	updates := make(map[string]interface{})
	var id int64

	if req.GetId() != nil {
		id = int64(req.GetId().GetValue())
	} else {
		err = fmt.Errorf("ProductId didn't set")
		return nil, err
	}
	if req.GetTitle() != nil {
		updates["title"] = req.GetTitle().GetValue()
	}
	if req.GetPrice() != nil {
		updates["price"] = req.GetPrice().GetValue()
	}
	if req.GetDescription() != nil {
		updates["description"] = req.GetDescription().GetValue()
	}
	if req.GetBrand() != nil {
		updates["brand"] = req.GetBrand().GetValue()
	}
	// 对于 Images：
	if req.Images != nil { // 注意：repeated 字段不会为 nil，除非用 oneof 或自定义
		updates["images"] = req.Images
	}
	if req.GetProcity() != nil {
		updates["procity"] = req.GetProcity().GetValue()
	}
	if req.GetRealSales() != nil {
		updates["real_sales"] = req.GetRealSales().GetValue()
	}
	err = s.productUpdate.Update(ctx, id, updates)
	return
}

func (s *UpdateProductService) UpsertES(ctx context.Context, id int64) error {
	return s.productUpdate.UpsertProductByDB(ctx, id)
}
