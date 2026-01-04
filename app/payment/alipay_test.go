package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/payment/biz/dal"
	"github.com/cloudwego/biz-demo/gomall/app/payment/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/payment/biz/model"
	"github.com/cloudwego/biz-demo/gomall/app/payment/biz/service"
	config_contract "github.com/cloudwego/biz-demo/gomall/common/config-contract"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/payment"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
	"testing"
)

func TestAliPay(t *testing.T) {
	godotenv.Load()
	config_contract.InitConf("../../common/config-contract/conf.yaml")
	dal.Init()
	ctx := context.Background()
	res, err := service.NewAliPayService(ctx).Run(&payment.ChargeReq{
		CheckoutId: uuid.New().String(),
		Amount:     10,
		UserId:     12,
		Subject:    "iphone 17 pro max",
	})
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(res.Url)
}

func TestGormErr(t *testing.T) {
	godotenv.Load()
	config_contract.InitConf("../../common/config-contract/conf.yaml")
	dal.Init()
	p, err := model.GetPaymentLog(mysql.DB, context.Background(), "12341412")
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 记录不存在
		fmt.Println("payment不存在")
		fmt.Println("用户:", p.State)
	} else if err != nil {
		// 其他错误
		fmt.Println("查询出错:", err)
	} else {
		// 查询成功
		fmt.Println("用户:", p)
	}
}
