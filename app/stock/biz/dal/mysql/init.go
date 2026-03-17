package mysql

import (
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/model"
	"github.com/cloudwego/biz-demo/gomall/app/stock/conf"
	"github.com/cloudwego/biz-demo/gomall/common/mtl"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/plugin/opentelemetry/tracing"
	"os"
	"sync"
)

var (
	db   *gorm.DB
	once sync.Once
	err  error
)

func GetDB() *gorm.DB {
	once.Do(func() {
		dsn := fmt.Sprintf(conf.GetConf().MySQL.DSN, os.Getenv("MYSQL_USER"), os.Getenv("MYSQL_PASSWORD"), os.Getenv("MYSQL_HOST"))
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
			PrepareStmt:            true,
			SkipDefaultTransaction: true,
			Logger:                 mtl.GormLogger(),
		})
		if err != nil {
			panic(err)
		}
		if os.Getenv("GO_ENV") != "online" {
			err = db.AutoMigrate(&model.Inventory{})
			if err != nil {
				panic(err)
			}
		}
		if err = db.Use(tracing.NewPlugin(tracing.WithoutMetrics(), tracing.WithTracerProvider(mtl.TracerProvider))); err != nil {
			panic(err)
		}
	})
	return db
}
