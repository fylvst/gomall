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
	product "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/product"
)

type SearchProductsService struct {
	esProductQuery *dal.ESProductQuery
} // NewSearchProductsService new SearchProductsService
func NewSearchProductsService(esProductQuery *dal.ESProductQuery) *SearchProductsService {
	return &SearchProductsService{esProductQuery: esProductQuery}
}

// Run create note info
func (s *SearchProductsService) Search(ctx context.Context, req *product.SearchProductsReq) (resp *product.SearchProductsResp, err error) {
	p, total, err := s.esProductQuery.SearchProduct(ctx, req.Query, int(req.Page), int(req.PageSize))
	return &product.SearchProductsResp{Results: p, Total: total}, err
}
