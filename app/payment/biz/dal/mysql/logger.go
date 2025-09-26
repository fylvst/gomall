package mysql

import (
	"github.com/cloudwego/biz-demo/gomall/app/payment/conf"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
	"gorm.io/gorm/logger"
	"log"
	"time"
)

func GormLogger() logger.Interface {
	w := &lumberjack.Logger{
		Filename:   conf.GetConf().MySQL.LogFileName,
		MaxSize:    conf.GetConf().MySQL.LogMaxSize,
		MaxBackups: conf.GetConf().MySQL.LogMaxBackups,
		MaxAge:     conf.GetConf().MySQL.LogMaxAge,
		Compress:   true,
	}
	return logger.New(
		log.New(zapcore.AddSync(w), "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold: time.Second,
			LogLevel:      logger.Info,
			Colorful:      false,
		},
	)
}
