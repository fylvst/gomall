package redis

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/stock/conf"
	"github.com/cloudwego/biz-demo/gomall/common/mtl"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/extra/redisprometheus/v9"
	"github.com/redis/go-redis/v9"
	"sync"
)

var (
	redisClient *redis.Client
	once        sync.Once
)

func GetClient() *redis.Client {
	once.Do(func() {
		redisClient = redis.NewClient(&redis.Options{
			Addr:     conf.GetConf().Redis.Address,
			Username: conf.GetConf().Redis.Username,
			Password: conf.GetConf().Redis.Password,
			DB:       conf.GetConf().Redis.DB,
		})
		if err := redisClient.Ping(context.Background()).Err(); err != nil {
			panic(err)
		}
		if err := redisotel.InstrumentTracing(redisClient); err != nil {
			klog.Error("redis tracing collect error ", err)
		}
		if err := mtl.Registry.Register(redisprometheus.NewCollector("default", "stock", redisClient)); err != nil {
			klog.Error("redis metric collect error ", err)
		}
		redisotel.InstrumentTracing(redisClient) //nolint:errcheck
	})
	return redisClient
}
