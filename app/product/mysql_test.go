package main

import (
	"encoding/json"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/dal"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/model"
	"github.com/cloudwego/biz-demo/gomall/app/product/conf"
	"github.com/cloudwego/biz-demo/gomall/common/mtl"
	"github.com/joho/godotenv"
	"gopkg.in/natefinch/lumberjack.v2"
	"os"
	"testing"
)

func TestInit(t *testing.T) {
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
	//list, err := readCategoriesFromFile("./category_data.json")
	list, err := readProductsFromFile("./product_data.json")
	if err != nil {
		panic(err)
	}
	err = mysql.DB.Create(list).Error
	if err != nil {
		panic(err)
	}
}

// 方法1: 从文件读取
func readCategoriesFromFile(filename string) ([]*model.Category, error) {
	// 读取文件内容
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %v", err)
	}

	// 解析JSON到结构体切片
	var categories []*model.Category
	if err := json.Unmarshal(data, &categories); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v", err)
	}

	return categories, nil
}

func readProductsFromFile(filename string) ([]*model.Product, error) {
	// 读取文件内容
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %v", err)
	}

	// 解析JSON到结构体切片
	var product []*model.Product
	if err := json.Unmarshal(data, &product); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v", err)
	}

	return product, nil
}
