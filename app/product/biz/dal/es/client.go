// Copyright 2023 CloudWeGo Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package es

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/model"
	"github.com/cloudwego/biz-demo/gomall/app/product/conf"
	"github.com/cloudwego/biz-demo/gomall/app/product/utils"
	"github.com/olivere/elastic/v7"
	"strconv"
	"sync"
)

// ES client
var (
	esOnce sync.Once
	esCli  *elastic.Client
)

// GetESClient get ES client
func GetESClient() *elastic.Client {
	if esCli != nil {
		return esCli
	}

	esOnce.Do(func() {
		cli, err := elastic.NewSimpleClient(
			elastic.SetURL(conf.GetConf().ElasticSearch.Address),
		)
		if err != nil {
			panic("new es client failed, err=" + err.Error())
		}
		esCli = cli
	})
	return esCli
}

func UpsertProductES(ctx context.Context, productId int64, product *model.Product) error {
	doc := utils.GetDocFromEntity(product)
	_, err := GetESClient().Update().Index(conf.GetConf().ElasticSearch.Index).Id(strconv.FormatInt(productId, 10)).Doc(doc).Upsert(doc).Refresh("true").Do(ctx)
	return err
}

func BatchGetProductById(ctx context.Context, productIds []int64) ([]*model.Product, error) {
	mgetSvc := GetESClient().MultiGet()
	for _, id := range productIds {
		mgetSvc.Add(elastic.NewMultiGetItem().
			Index(conf.GetConf().ElasticSearch.Index).
			Id(strconv.FormatInt(id, 10)))
	}
	rsp, err := mgetSvc.Do(ctx)
	if err != nil {
		return nil, err
	}
	entities := make([]*model.Product, 0)
	for _, doc := range rsp.Docs {
		entities = append(entities, utils.GetEntityFromSource(string(doc.Source)))
	}
	return entities, nil
}

func SearchProduct(ctx context.Context, filter map[string]interface{}) ([]*model.Product, error) {
	boolQuery := elastic.NewBoolQuery()
	for k, v := range filter {
		boolQuery.Should(elastic.NewMatchQuery(k, v))
	}
	searchResult, err := GetESClient().Search().
		Index(conf.GetConf().ElasticSearch.Index).
		Query(boolQuery).
		Size(10000).
		From(0).
		Do(ctx)
	if err != nil {
		return nil, err
	}
	if searchResult.Hits.TotalHits.Value <= 0 || len(searchResult.Hits.Hits) <= 0 {
		return []*model.Product{}, nil
	}
	ret := make([]*model.Product, 0)
	for _, hit := range searchResult.Hits.Hits {
		ret = append(ret, utils.GetEntityFromSource(string(hit.Source)))
	}
	return ret, nil
}
