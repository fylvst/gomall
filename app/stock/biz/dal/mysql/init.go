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
)

var (
	DB  *gorm.DB
	err error
)

func Init() {
	dsn := fmt.Sprintf(conf.GetConf().MySQL.DSN, os.Getenv("MYSQL_USER"), os.Getenv("MYSQL_PASSWORD"), os.Getenv("MYSQL_HOST"))
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		PrepareStmt:            true,
		SkipDefaultTransaction: true,
		Logger:                 mtl.GormLogger(),
	})
	if err != nil {
		panic(err)
	}
	if os.Getenv("GO_ENV") != "online" {
		needDemoData := !DB.Migrator().HasTable(&model.Inventory{})
		err = DB.AutoMigrate(&model.Inventory{})
		if err != nil {
			panic(err)
		}
		if needDemoData {
			for i := 1; i < 12; i++ {
				fmt.Println("inserting...")
				err = DB.Exec(
					"INSERT INTO `product`.`inventory` (id, created_at, updated_at, product_id, total_stock, locked_stock, sold_stock) VALUES (?, ?, ?, ?, ?, ?, ?)",
					i,
					"2023-12-06 15:05:06",
					"2023-12-06 15:05:06",
					i,
					200,
					0,
					0,
				).Error
				if err != nil {
					panic(err)
				}
			}
		}
	}
	if err = DB.Use(tracing.NewPlugin(tracing.WithoutMetrics(), tracing.WithTracerProvider(mtl.TracerProvider))); err != nil {
		panic(err)
	}
}
