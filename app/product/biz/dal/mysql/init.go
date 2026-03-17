// Copyright 2024 CloudWeGo Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package mysql

import (
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/model"
	"os"
	"sync"

	"github.com/cloudwego/biz-demo/gomall/common/mtl"

	"github.com/cloudwego/biz-demo/gomall/app/product/conf"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/plugin/opentelemetry/tracing"
)

var (
	db   *gorm.DB
	err  error
	once sync.Once
)

func GetDB() *gorm.DB {
	once.Do(func() {
		dsn := fmt.Sprintf(conf.GetConf().MySQL.DSN, os.Getenv("MYSQL_USER"), os.Getenv("MYSQL_PASSWORD"), os.Getenv("MYSQL_HOST"))
		db, err = gorm.Open(mysql.Open(dsn),
			&gorm.Config{
				PrepareStmt:            true,
				SkipDefaultTransaction: true,
				Logger:                 mtl.GormLogger(),
			},
		)
		if err != nil {
			panic(err)
		}
		if !db.Migrator().HasTable(&model.Product{}) {
			db.AutoMigrate( //nolint:errcheck
				&model.Product{},
				&model.Category{},
				&model.ProductOutbox{},
			)
		}
		if err = db.Use(tracing.NewPlugin(tracing.WithoutMetrics(), tracing.WithTracerProvider(mtl.TracerProvider))); err != nil {
			panic(err)
		}
	})
	return db
}
