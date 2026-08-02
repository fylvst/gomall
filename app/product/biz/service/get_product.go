// Copyright 2024 CloudWeGo Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package service

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/converter"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/dal"
	product "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/product"
	"github.com/cloudwego/kitex/pkg/kerrors"
)

type GetProductService struct {
	cachedProductQuery *dal.CachedProductQuery
	shopQuery          *dal.ShopQuery
} // NewGetProductService new GetProductService
func NewGetProductService(cachedProductQuery *dal.CachedProductQuery, shopQuery *dal.ShopQuery) *GetProductService {
	return &GetProductService{cachedProductQuery: cachedProductQuery, shopQuery: shopQuery}
}

// Confirm create note info
func (s *GetProductService) Get(ctx context.Context, req *product.GetProductReq) (resp *product.GetProductResp, err error) {
	// Finish your business logic.
	if req.Id == 0 {
		return nil, kerrors.NewBizStatusError(40000, "product id is required")
	}

	p, err := s.cachedProductQuery.GetById(ctx, int(req.Id))
	if err != nil {
		return nil, err
	}
	/*shop, err := s.shopQuery.GetShopById(ctx, p.ShopId)
	if err != nil {
		return nil, err
	}
	return &product.GetProductResp{
		Product: converter.ConvertEntity2DTO(p, shop),
	}, err*/
	return &product.GetProductResp{
		Product: converter.ConvertEntity2DTO1(p),
	}, err
}

func (s *GetProductService) BatchGet(ctx context.Context, req *product.BatchGetProductReq) (resp *product.BatchGetProductResp, err error) {
	resp = &product.BatchGetProductResp{}
	for _, id := range req.Ids {
		p, err := s.cachedProductQuery.GetById(ctx, int(id))
		if err != nil {
			return nil, err
		}
		shop, err := s.shopQuery.GetShopById(ctx, p.ShopId)
		if err != nil {
			return nil, err
		}
		resp.Products = append(resp.Products, converter.ConvertEntity2DTO(p, shop))
	}
	return resp, nil
}

func (s *GetProductService) ListProducts(ctx context.Context, req *product.ListProductsReq) (resp *product.ListProductsResp, err error) {
	// Finish your business logic.
	c, total, err := s.cachedProductQuery.ProductQuery.GetProductsByCategoryName(ctx, req.CategoryName, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, err
	}
	resp = &product.ListProductsResp{Total: total}
	for _, v := range c {
		p := &product.Product{
			Id:          v.Id,
			Title:       v.Title,
			Description: v.Description,
			ShopName:    v.ShopName,
			Brand:       v.Brand,
			Images:      v.Images,
			Price:       v.Price,
			Procity:     v.Procity,
			RealSales:   int32(v.RealSales),
		}
		resp.Products = append(resp.Products, p)
	}

	return resp, nil
}
