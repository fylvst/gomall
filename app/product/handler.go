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

package main

import (
	"context"

	"github.com/cloudwego/biz-demo/gomall/app/product/biz/service"
	product "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/product"
)

// ProductCatalogServiceImpl implements the last service interface defined in the IDL.
type ProductCatalogServiceImpl struct {
	getProductService    *service.GetProductService
	addProductService    *service.AddProductService
	searchProductService *service.SearchProductsService
	updateProductService *service.UpdateProductService
}

// ListProducts implements the ProductCatalogServiceImpl interface.
func (s *ProductCatalogServiceImpl) ListProducts(ctx context.Context, req *product.ListProductsReq) (resp *product.ListProductsResp, err error) {
	resp, err = s.getProductService.ListProducts(ctx, req)

	return resp, err
}

// GetProduct implements the ProductCatalogServiceImpl interface.
func (s *ProductCatalogServiceImpl) GetProduct(ctx context.Context, req *product.GetProductReq) (resp *product.GetProductResp, err error) {
	resp, err = s.getProductService.Get(ctx, req)

	return resp, err
}

func (s *ProductCatalogServiceImpl) BatchGetProduct(ctx context.Context, req *product.BatchGetProductReq) (resp *product.BatchGetProductResp, err error) {
	resp, err = s.getProductService.BatchGet(ctx, req)
	return resp, err
}

// SearchProducts implements the ProductCatalogServiceImpl interface.
func (s *ProductCatalogServiceImpl) SearchProducts(ctx context.Context, req *product.SearchProductsReq) (resp *product.SearchProductsResp, err error) {
	resp, err = s.searchProductService.Search(ctx, req)

	return resp, err
}

func (s *ProductCatalogServiceImpl) Add(ctx context.Context, req *product.AddProductReq) (resp *product.AddProductResp, err error) {
	resp, err = s.addProductService.Run(ctx, req)

	return resp, err
}

func (s *ProductCatalogServiceImpl) Update(ctx context.Context, req *product.UpdateProductReq) (resp *product.UpdateProductResp, err error) {
	resp, err = s.updateProductService.Update(ctx, req)
	return resp, err
}
