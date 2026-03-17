package main

import (
	"context"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/dal"
	"github.com/cloudwego/biz-demo/gomall/app/facade/infra/mtl"
	"github.com/cloudwego/biz-demo/gomall/app/facade/infra/rpc"
	config_contract "github.com/cloudwego/biz-demo/gomall/common/config-contract"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/user"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/joho/godotenv"
	"testing"
)

func TestRoute(t *testing.T) {
	h := server.New()
	v1 := h.Group("/api/v1")
	g1 := v1.Group("/")
	g1.GET("/g1", nil)
	g2 := v1.Group("/")
	g2.GET("/g2", nil)
	fmt.Println(g1.BasePath())
	fmt.Println(g2.BasePath())
}

func TestAddUser(t *testing.T) {
	_ = godotenv.Load()

	config_contract.InitConf("../../common/config-contract/conf.yaml")
	mtl.InitMtl()
	rpc.InitClient()
	dal.Init()
	for i := 0; i < 10; i++ {
		resp, err := rpc.UserClient.Register(context.Background(), &user.RegisterReq{
			Email:           fmt.Sprintf("274487904%d@qq.com", i),
			Password:        "12345678",
			ConfirmPassword: "12345678",
		})
		if err != nil {
			panic(err)
		}
		fmt.Println(resp)
	}

}
