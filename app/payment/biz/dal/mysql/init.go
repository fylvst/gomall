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
	"os"
	"sync"

	"github.com/cloudwego/biz-demo/gomall/app/payment/biz/model"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	db   *gorm.DB
	err  error
	once sync.Once
)

func GetDB() *gorm.DB {
	once.Do(func() {
		dsn := "root:root@tcp(mysql:3306)/payment?charset=utf8mb4&parseTime=True&loc=Local"
		db, err = gorm.Open(mysql.Open(dsn),
			&gorm.Config{
				PrepareStmt:            true,
				SkipDefaultTransaction: true,
				Logger:                 GormLogger(),
			},
		)
		if err != nil {
			panic(err)
		}
		if os.Getenv("GO_ENV") != "online" {
			db.AutoMigrate( //nolint:errcheck
				&model.PaymentLog{},
			)
		}
	})
	return db
}
