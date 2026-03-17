package main

import (
	"context"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/checkout/biz/dal/redis"
	"github.com/joho/godotenv"
	"testing"
)

func TestProductCache(t *testing.T) {
	_ = godotenv.Load()
	redisClient := redis.GetRedisClient()
	cacheKey := fmt.Sprintf("%s:product_%d", "cloudwego_shop", 3)
	val, err := redisClient.Get(context.Background(), cacheKey).Bytes()
	if err != nil {
		t.Error(err)
	} else {
		fmt.Println(val)
	}
}
