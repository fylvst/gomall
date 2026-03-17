package config_contract

import (
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/kr/pretty"
	"gopkg.in/validator.v2"
	"gopkg.in/yaml.v2"
	"os"
	"sync"
)

var (
	conf *Config
	once sync.Once
)

type Config struct {
	Kafka  Kafka  `json:"kafka"`
	AliPay AliPay `yaml:"alipay"`
}

type Kafka struct {
	Topic    TopicConfig   `yaml:"topic"`
	Consumer ConsumerGroup `yaml:"consumer"`
}

type TopicConfig struct {
	OrderCreate    string `yaml:"order_create"`
	OrderOutboxCDC string `yaml:"order_outbox_cdc"`
	OrderPaid      string `yaml:"order_paid"`
	OrderCancel    string `yaml:"order_cancel"`
	OrderCreated   string `yaml:"order_created"`
	OrderTimeout   string `yaml:"order_timeout"`
	EmptyCart      string `yaml:"empty_cart"`
	PaymentSuccess string `yaml:"payment_success"`
	PaymentFailed  string `yaml:"payment_failed"`
	InventoryLock  string `yaml:"inventory_lock"`
	RollbackDeduct string `yaml:"rollback_deduct"`
	ConfirmDeduct  string `yaml:"confirm_deduct"`
	ProductEvent   string `yaml:"product_event"`
}

type ConsumerGroup struct {
	OrderGroupId     string `yaml:"order_group_id"`
	PaymentGroupId   string `yaml:"payment_group_id"`
	InventoryGroupId string `yaml:"inventory_group_id"`
	CartGroupId      string `yaml:"cart_group_id"`
	ProductGroupId   string `yaml:"product_group_id"`
	CheckoutGroupId  string `yaml:"checkout_group_id"`
}

type AliPay struct {
	AppId      string `yaml:"app_id"`
	PrivateKey string `yaml:"private_key"`
	PublicKey  string `yaml:"public_key"`
	NotifyUrl  string `yaml:"notify_url"`
	ReturnUrl  string `yaml:"return_url"`
}

func InitConf(confFileRelPath string) {
	content, err := os.ReadFile(confFileRelPath)
	if err != nil {
		panic(err)
	}

	conf = new(Config)
	err = yaml.Unmarshal(content, conf)
	if err != nil {
		hlog.Error("parse yaml error - %v", err)
		panic(err)
	}
	if err := validator.Validate(conf); err != nil {
		hlog.Error("validate config error - %v", err)
		panic(err)
	}
	pretty.Printf("%+v\n", conf)
}

func GetConf() *Config {
	return conf
}
