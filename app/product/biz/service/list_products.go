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
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/dal"
	"github.com/cloudwego/kitex/pkg/klog"

	"github.com/cloudwego/biz-demo/gomall/app/product/biz/dal/mysql"
	product "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/product"
)

type ListProductsService struct {
	ctx context.Context
} // NewListProductsService new ListProductsService
func NewListProductsService(ctx context.Context) *ListProductsService {
	return &ListProductsService{ctx: ctx}
}

// Run create note info
func (s *ListProductsService) Run(req *product.ListProductsReq) (resp *product.ListProductsResp, err error) {
	// Finish your business logic.
	klog.Infof("ListProductService Req:%+v", req)
	c, total, err := dal.GetProductsByCategoryName(mysql.DB, s.ctx, req.CategoryName, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, err
	}
	resp = &product.ListProductsResp{Total: total}
	for _, v := range c {
		shop, err := dal.GetShopById(mysql.DB, s.ctx, v.ShopId)
		if err != nil {
			return nil, err
		}
		p := &product.Product{
			Id:          uint32(v.ID),
			Title:       v.Title,
			Description: v.Description,
			ShopName:    shop.Name,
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
