package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/dal"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/dal/redis"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/model"
	"testing"
)

func TestProductQuery(t *testing.T) {
	product, err := dal.NewCachedProductQuery(dal.NewProductQuery(mysql.GetDB()), redis.GetClient(), dal.GetSf()).GetById(context.Background(), 3)
	if err != nil {
		panic(err)
	}
	fmt.Printf("product:%+v\n", product)
}

func TestGetFromRedis(t *testing.T) {
	cacheKey := fmt.Sprintf("%s_%s_%d", "cloudwego_shop", "product_by_id", 3)
	fmt.Println(cacheKey)
	res := redis.GetClient().Get(context.Background(), cacheKey)
	if res.Err() != nil {
		panic(res.Err())
	}
	cachedBytes, err := res.Bytes()
	if err != nil {
		panic(err)
	}
	product := &model.Product{}
	err = json.Unmarshal(cachedBytes, product)
	if err != nil {
		panic(err)
	}
	fmt.Printf("product:%+v\n", product)
}
