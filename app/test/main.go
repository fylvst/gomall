package main

import (
	"context"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/test/rpc"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/user"
	"time"
)

func Login(ctx context.Context) {
	req := user.LoginReq{Email: "2744879038@qq.com", Password: "123456"}
	resp, err := rpc.UserClient.Login(ctx, &req)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(resp)
}

func Register(ctx context.Context) {
	req := user.RegisterReq{Email: "3414879039@qq.com", Password: "123456", ConfirmPassword: "123456"}
	resp, err := rpc.UserClient.Register(ctx, &req)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(resp)
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	rpc.InitClient()
	Login(ctx)
	//forcibly closed by the remote host 这个错误是由于本客户端关闭产生的
	time.Sleep(time.Second * 20)
}
