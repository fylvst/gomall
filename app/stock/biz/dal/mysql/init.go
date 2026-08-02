package mysql

import (
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/model"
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
		dsn := "root:root@tcp(mysql:3306)/product?charset=utf8mb4&parseTime=True&loc=Local"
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
