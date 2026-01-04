package pay

import (
	config_contract "github.com/cloudwego/biz-demo/gomall/common/config-contract"
	"github.com/smartwalle/alipay/v3"
	"log"
	"os"
)

var AliPayClient *alipay.Client

func Init() {
	var err error
	content, err := os.ReadFile(config_contract.GetConf().AliPay.PrivateKey)
	if err != nil {
		log.Fatal("读取文件失败:", err)
	}
	client, err := alipay.New(config_contract.GetConf().AliPay.AppId, string(content), false, alipay.WithSandboxGateway("https://openapi-sandbox.dl.alipaydev.com/gateway.do"))
	if err != nil {
		panic(err)
	}
	piblicKey, err := os.ReadFile(config_contract.GetConf().AliPay.PublicKey)
	if err := client.LoadAliPayPublicKey(string(piblicKey)); err != nil {
		panic(err)
	}
	AliPayClient = client
}
