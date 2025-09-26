package mysql

import (
	"github.com/cloudwego/biz-demo/gomall/app/user/conf"
	"github.com/cloudwego/kitex/pkg/klog"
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
	klog.Infof("Filename%s,MaxSize%s,MaxBackups%s,MaxAge%s,Compress%s", w.Filename, w.MaxSize, w.MaxBackups, w.MaxAge, w.Compress)
	return logger.New(
		log.New(zapcore.AddSync(w), "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold: time.Second,
			LogLevel:      logger.Info,
			Colorful:      false,
		},
	)
}
