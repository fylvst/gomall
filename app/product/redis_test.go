package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/dal"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/dal/redis"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/model"
	"github.com/cloudwego/biz-demo/gomall/app/product/conf"
	"github.com/cloudwego/biz-demo/gomall/common/mtl"
	"github.com/joho/godotenv"
	"gopkg.in/natefinch/lumberjack.v2"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	_ = godotenv.Load()
	mtl.InitLog(&lumberjack.Logger{
		Filename:   conf.GetConf().Kitex.LogFileName,
		MaxSize:    conf.GetConf().Kitex.LogMaxSize,
		MaxBackups: conf.GetConf().Kitex.LogMaxBackups,
		MaxAge:     conf.GetConf().Kitex.LogMaxAge,
	})
	mtl.InitTracing(serviceName)
	mtl.InitMetric(serviceName, conf.GetConf().Kitex.MetricsPort, conf.GetConf().Registry.RegistryAddress[0])
	dal.Init()

	code := m.Run()
	os.Exit(code)
}

func TestProductQuery(t *testing.T) {
	product, err := model.NewCachedProductQuery(model.NewProductQuery(context.Background(), mysql.DB), redis.RedisClient).GetById(3)
	if err != nil {
		panic(err)
	}
	fmt.Printf("product:%+v\n", product)
}

func TestGetFromRedis(t *testing.T) {
	cacheKey := fmt.Sprintf("%s_%s_%d", "cloudwego_shop", "product_by_id", 3)
	fmt.Println(cacheKey)
	res := redis.RedisClient.Get(context.Background(), cacheKey)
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
