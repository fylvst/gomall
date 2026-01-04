package main

import (
	"context"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/dal/redis"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/model"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/service"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/stock"
	"github.com/joho/godotenv"
	"testing"
)

func TestInit(t *testing.T) {
	_ = godotenv.Load()
	mysql.Init()
	fmt.Println("existing:", mysql.DB.Migrator().HasTable(&model.Inventory{}))
	res := []model.Inventory{}
	mysql.DB.Model(model.Inventory{}).Find(&res)
	fmt.Println(res)
}
func TestRollbackDeduct(t *testing.T) {
	_ = godotenv.Load()
	mysql.Init()
	redis.Init()
	_, err := service.NewRollbackDeductService(context.Background()).Run(&stock.RollbackStockReq{ProductId: 10, StockNum: 1, CheckoutId: "ae636e07-b538-11f0-b617-dc1ba1ce0d6b"})
	if err != nil {
		panic(err)
	}
}

func TestInitMysqlInventory(t *testing.T) {
	_ = godotenv.Load()
	mysql.Init()
	products := []model.Product{}
	if err := mysql.DB.Model(&model.Product{}).Find(&products).Error; err != nil {
		panic(err)
	}
	for _, product := range products {
		i := model.Inventory{ProductId: uint32(product.ID), TotalStock: 1000, AvailableStock: 1000, LockedStock: 0, SoldStock: 0}
		if err := mysql.DB.Create(&i).Error; err != nil {
			panic(err)
		}
	}
	fmt.Printf("updated %d inventory:", len(products))
}
