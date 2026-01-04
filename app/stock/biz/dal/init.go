package dal

import (
	"context"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/dal/redis"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/model"
	"gorm.io/gorm"
)

// 服务启动时或商品上架时，从 MySQL 加载库存到 Redis
func WarmUpInventory(ctx context.Context, db *gorm.DB) error {
	// 1. 从 MySQL 查询库存
	var dbInventory []model.Inventory
	if err := db.Model(&model.Inventory{}).Find(&dbInventory).Error; err != nil {
		return fmt.Errorf("failed to get inventory from DB: %w", err)
	}

	if len(dbInventory) == 0 {
		return nil
	}

	pipe := redis.RedisClient.Pipeline()
	for _, stock := range dbInventory {
		// 2. 初始化到 Redis
		stockKey := fmt.Sprintf("inventory:stock:%d", stock.ProductId)
		lockedKey := fmt.Sprintf("inventory:locked:%d", stock.ProductId)
		versionKey := fmt.Sprintf("inventory:version:%d", stock.ProductId)

		pipe.SetNX(ctx, stockKey, stock.TotalStock, 0)
		pipe.SetNX(ctx, lockedKey, stock.LockedStock, 0)
		pipe.SetNX(ctx, versionKey, 1, 0)
	}
	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to execute pipe command: %w", err)
	}
	return nil
}

func Init() {
	mysql.Init()
	redis.Init()
	WarmUpInventory(context.Background(), mysql.DB)
	d := NewInventoryService(context.Background(), mysql.DB, redis.RedisClient)
	d.StartInventorySync()
}
