package main

import (
	"context"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/dal"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/dal/redis"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/model"
	"github.com/cloudwego/biz-demo/gomall/app/stock/conf"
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
func TestCacheStock(t *testing.T) {
	redisService := dal.NewInventoryService(context.Background(), mysql.DB, redis.RedisClient)
	/*err := redisService.WarmUpInventory(context.Background())
	if err != nil {
		t.Error(err)
	}*/
	pre, err := redisService.GetInventory(2)
	if err != nil {
		panic(err)
	}
	fmt.Printf("pre:%+v\n", pre)
	res, err := redisService.PreDeductStock(&model.DeductRequest{
		ProductId:  2,
		Quantity:   20,
		CheckoutId: "1",
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("preductResult:%+v\n", res)
	after, err := redisService.GetInventory(2)
	if err != nil {
		panic(err)
	}
	fmt.Printf("afterResult:%+v\n", after)
}

func TestConfirm(t *testing.T) {
	redisService := dal.NewInventoryService(context.Background(), mysql.DB, redis.RedisClient)
	err := redisService.ConfirmDeduct(&model.ConfirmRequest{
		ProductId:  2,
		Quantity:   5,
		CheckoutId: "1",
	})
	if err != nil {
		panic(err)
	}
}
