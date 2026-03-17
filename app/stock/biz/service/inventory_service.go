package service

import (
	"context"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/model"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"log"
	"strconv"
	"strings"
	"time"
)

type InventoryService struct {
	db      *gorm.DB
	client  *redis.Client
	scripts map[string]*redis.Script
}

func NewInventoryService(db *gorm.DB, client *redis.Client) *InventoryService {
	s := &InventoryService{
		db:      db,
		client:  client,
		scripts: make(map[string]*redis.Script),
	}

	s.scripts["deduct"] = redis.NewScript(`
		-- atomic_deduct.lua
		-- KEYS[1]: stock_key, KEYS[2]: locked_key
		-- ARGV[1]: sku, ARGV[2]: quantity
		
		-- 检查可用库存
		-- 总库存
		local available_stock = tonumber(redis.call('GET', KEYS[1])) or 0
		local locked_stock = tonumber(redis.call('GET', KEYS[2])) or 0
		-- 可用库存
		local actual_available = available_stock - locked_stock
		
		if actual_available < tonumber(ARGV[2]) then
			return {false, "INSUFFICIENT_STOCK"}
		end
		
		-- 增加锁定库存
		redis.call('INCRBY', KEYS[2], ARGV[2])
		
		return {true, "SUCCESS", actual_available - tonumber(ARGV[2])}
    `)
	s.scripts["confirm"] = redis.NewScript(`
        -- atomic_confirm.lua
		-- KEYS[1]: stock_key, KEYS[2]: locked_key
		-- ARGV[1]: sku, ARGV[2]: quantity
		
		-- 扣减实际库存，减少锁定库存
		local stock = tonumber(redis.call('GET', KEYS[1])) or 0
		local locked = tonumber(redis.call('GET', KEYS[2])) or 0
		
		if locked < tonumber(ARGV[2]) then
			return {false, "LOCKED_STOCK_INSUFFICIENT"}
		end
		
		-- 扣减库存
		redis.call('DECRBY', KEYS[1], ARGV[2])
		-- 减少锁定库存
		redis.call('DECRBY', KEYS[2], ARGV[2])
		
		return {true, "CONFIRMED"}  
    `)
	s.scripts["rollback"] = redis.NewScript(`
        -- atomic_rollback.lua
		-- KEYS[1]: stock_key, KEYS[2]: locked_key
		-- ARGV[1]: sku, ARGV[2]: quantity
		
		local locked = tonumber(redis.call('GET', KEYS[2])) or 0
		if locked < tonumber(ARGV[2]) then
			return {false, "LOCKED_STOCK_INSUFFICIENT"}
		end
		
		-- 减少锁定库存（回滚）
		redis.call('DECRBY', KEYS[2], ARGV[2])
		return {true, "ROLLBACK_SUCCESS"}
    `)
	return s
}

// 获取库存信息
func (s *InventoryService) GetInventory(ctx context.Context, productId uint32) (*model.InventoryInfo, error) {
	stockKey := fmt.Sprintf("inventory:stock:%d", productId)
	lockedKey := fmt.Sprintf("inventory:locked:%d", productId)

	pipe := s.client.Pipeline()
	stockCmd := pipe.Get(ctx, stockKey)
	lockedCmd := pipe.Get(ctx, lockedKey)

	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return nil, err
	}

	stock, _ := strconv.Atoi(stockCmd.Val())
	locked, _ := strconv.Atoi(lockedCmd.Val())

	return &model.InventoryInfo{
		ProductId:   productId,
		Stock:       int64(stock),
		LockedStock: int64(locked),
		Available:   int64(stock - locked),
	}, nil
}

// 预扣库存（下单时调用）
func (s *InventoryService) PreDeductStock(ctx context.Context, req *model.DeductRequest) (*model.DeductResult, error) {
	stockKey := fmt.Sprintf("inventory:stock:%d", req.ProductStockItem.ProductId)
	lockedKey := fmt.Sprintf("inventory:locked:%d", req.ProductStockItem.ProductId)

	result, err := s.scripts["deduct"].Run(ctx, s.client,
		[]string{stockKey, lockedKey},
		strconv.FormatUint(uint64(req.ProductStockItem.ProductId), 10),
		strconv.FormatInt(req.ProductStockItem.Quantity, 10)).Result()

	if err != nil {
		return nil, err
	}

	arr, ok := result.([]interface{})
	if !ok || len(arr) < 2 {
		return nil, fmt.Errorf("unexpected lua result: %+v", result)
	}

	message := arr[1].(string)
	if arr[0] == nil {
		return &model.DeductResult{
			Success: false,
			Message: message,
		}, nil
	}

	//availableAfter := arr[2].(int64)
	return &model.DeductResult{
		Success: true,
		Message: message,
		//AvailableAfter: availableAfter,
	}, nil
}

func (s *InventoryService) BatchPreDeductStock(ctx context.Context, req *model.BatchDeductRequest) (*model.DeductResult, error) {
	checkoutKey := fmt.Sprintf("inventory:checkout:%d", req.OrderId)
	keys := make([]string, 0)
	argvs := []string{strconv.Itoa(len(req.ProductStockItems))}
	ids := []string{}
	for _, v := range req.ProductStockItems {
		stockKey := fmt.Sprintf("inventory:stock:%d", v.ProductId)
		lockedKey := fmt.Sprintf("inventory:locked:%d", v.ProductId)
		keys = append(keys, stockKey, lockedKey)
		argvs = append(argvs, strconv.FormatInt(v.Quantity, 10))
		ids = append(ids, strconv.FormatUint(uint64(v.ProductId), 10))
	}
	argvs = append(argvs, ids...)
	argvs = append(argvs, strconv.FormatInt(req.OrderId, 10))
	keys = append(keys, checkoutKey)
	result, err := s.scripts["batch_deduct"].Run(ctx, s.client,
		keys, argvs).Result()
	if err != nil {
		return nil, err
	}

	arr, ok := result.([]interface{})
	if !ok || len(arr) < 2 {
		return nil, fmt.Errorf("unexpected lua result: %+v", result)
	}

	message := arr[1].(string)
	if arr[0] == nil {
		return &model.DeductResult{
			Success: false,
			Message: message,
		}, nil
	}

	//availableAfter := arr[2].(int64)
	return &model.DeductResult{
		Success: true,
		Message: message,
		//AvailableAfter: availableAfter,
	}, nil
}

// 确认扣减（支付成功时调用）
func (s *InventoryService) ConfirmDeduct(ctx context.Context, req *model.ConfirmRequest) error {
	stockKey := fmt.Sprintf("inventory:stock:%d", req.ProductStockItem.ProductId)
	lockedKey := fmt.Sprintf("inventory:locked:%d", req.ProductStockItem.ProductId)

	result, err := s.scripts["confirm"].Run(ctx, s.client,
		[]string{stockKey, lockedKey},
		strconv.FormatUint(uint64(req.ProductStockItem.ProductId), 10),
		strconv.FormatInt(req.ProductStockItem.Quantity, 10)).Result()

	if err != nil {
		return err
	}

	results := result.([]interface{})
	if results[0] == nil {
		return fmt.Errorf("confirm failed: %s", results[1].(string))
	}
	go s.asyncUpdateSoldStock([]*model.ProductStockItem{&req.ProductStockItem})
	return nil
}

func (s *InventoryService) BatchConfirmDeduct(ctx context.Context, req *model.BatchConfirmRequest) error {
	checkoutKey := fmt.Sprintf("inventory:checkout:%d", req.OrderId)
	keys := make([]string, 0)
	argvs := []string{strconv.Itoa(len(req.ProductStockItems))}
	ids := []string{}
	for _, v := range req.ProductStockItems {
		stockKey := fmt.Sprintf("inventory:stock:%d", v.ProductId)
		lockedKey := fmt.Sprintf("inventory:locked:%d", v.ProductId)
		keys = append(keys, stockKey, lockedKey)
		argvs = append(argvs, strconv.FormatInt(v.Quantity, 10))
		ids = append(ids, strconv.FormatUint(uint64(v.ProductId), 10))
	}
	argvs = append(argvs, ids...)
	argvs = append(argvs, strconv.FormatInt(req.OrderId, 10))
	keys = append(keys, checkoutKey)
	result, err := s.scripts["batch_confirm"].Run(ctx, s.client,
		keys, argvs).Result()

	if err != nil {
		return err
	}

	results := result.([]interface{})
	if results[0] == nil {
		return fmt.Errorf("confirm failed: %s", results[1].(string))
	}
	go s.asyncUpdateSoldStock(req.ProductStockItems)
	return nil
}

// 更新mysql中的已售库存
func (s *InventoryService) asyncUpdateSoldStock(items []*model.ProductStockItem) {
	for _, v := range items {
		if err := s.db.Model(model.Inventory{}).
			Where("product_id = ?", v.ProductId).
			Update("sold_stock", gorm.Expr("sold_stock + ?", v.Quantity)).
			Error; err != nil {
			klog.Infof("Failed to update sold stock for product %d: %v\n", v.ProductId, err)
		}
	}

}

// 回滚库存（取消订单时调用）
func (s *InventoryService) RollbackDeduct(ctx context.Context, req *model.RollbackRequest) error {
	stockKey := fmt.Sprintf("inventory:stock:%d", req.ProductStockItem.ProductId)
	lockedKey := fmt.Sprintf("inventory:locked:%d", req.ProductStockItem.ProductId)

	result, err := s.scripts["rollback"].Run(ctx, s.client,
		[]string{stockKey, lockedKey},
		strconv.FormatUint(uint64(req.ProductStockItem.ProductId), 10),
		strconv.FormatInt(req.ProductStockItem.Quantity, 10)).Result()

	if err != nil {
		return err
	}

	results := result.([]interface{})
	if results[0] == nil {
		return fmt.Errorf("rollback failed: %s", results[1].(string))
	}

	return nil
}

func (s *InventoryService) BatchRollBackDeduct(ctx context.Context, req *model.BatchRollbackRequest) error {
	checkoutKey := fmt.Sprintf("inventory:checkout:%d", req.OrderId)
	keys := make([]string, 0)
	argvs := []string{strconv.Itoa(len(req.ProductStockItems))}
	ids := []string{}
	for _, v := range req.ProductStockItems {
		stockKey := fmt.Sprintf("inventory:stock:%d", v.ProductId)
		lockedKey := fmt.Sprintf("inventory:locked:%d", v.ProductId)
		keys = append(keys, stockKey, lockedKey)
		argvs = append(argvs, strconv.FormatInt(v.Quantity, 10))
		ids = append(ids, strconv.FormatUint(uint64(v.ProductId), 10))
	}
	argvs = append(argvs, ids...)
	argvs = append(argvs, strconv.FormatInt(req.OrderId, 10))
	keys = append(keys, checkoutKey)

	result, err := s.scripts["batch_rollback"].Run(ctx, s.client,
		keys, argvs).Result()

	if err != nil {
		return err
	}

	results := result.([]interface{})
	if results[0] == nil {
		return fmt.Errorf("rollback failed: %s", results[1].(string))
	}

	return nil
}

// 定期将 Redis 中的库存同步到 MySQL，保证最终一致性
func (s *InventoryService) StartInventorySync(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(30 * time.Second) // 每30秒同步一次
		defer ticker.Stop()

		for range ticker.C {
			s.syncInventoryToDB(ctx)
		}
	}()
}

func (s *InventoryService) syncInventoryToDB(ctx context.Context) error {
	// 1. 扫描 Redis 中所有库存 Key
	var cursor uint64
	var keys []string

	for {
		var err error
		keys, cursor, err = s.client.Scan(ctx, cursor, "inventory:stock:*", 100).Result()
		if err != nil {
			return err
		}

		// 2. 批量同步每个 SKU
		for _, stockKey := range keys {
			id := strings.TrimPrefix(stockKey, "inventory:stock:")
			productId, _ := strconv.Atoi(id)
			if err := s.syncSingleInventory(ctx, uint32(productId)); err != nil {
				log.Printf("Failed to sync inventory for product %s: %v", id, err)
				continue
			}
		}

		if cursor == 0 {
			break
		}
	}
	return nil
}

func (s *InventoryService) syncSingleInventory(ctx context.Context, productId uint32) error {
	// 获取 Redis 中的库存数据
	stockKey := fmt.Sprintf("inventory:stock:%d", productId)
	lockedKey := fmt.Sprintf("inventory:locked:%d", productId)

	pipe := s.client.Pipeline()
	stockCmd := pipe.Get(ctx, stockKey)
	lockedCmd := pipe.Get(ctx, lockedKey)

	if _, err := pipe.Exec(ctx); err != nil {
		return err
	}

	stock, _ := strconv.Atoi(stockCmd.Val())
	locked, _ := strconv.Atoi(lockedCmd.Val())

	// 更新到 MySQL
	return s.db.Model(&model.Inventory{}).
		Where("product_id = ?", productId).
		Updates(map[string]interface{}{
			"total_stock":     stock,
			"locked_stock":    locked,
			"available_stock": stock + locked,
		}).Error
}

// 服务启动时或商品上架时，从 MySQL 加载库存到 Redis
func (s *InventoryService) WarmUpInventory(ctx context.Context) error {
	// 1. 从 MySQL 查询库存
	var dbInventory []model.Inventory
	if err := s.db.Model(&model.Inventory{}).Find(&dbInventory).Error; err != nil {
		return fmt.Errorf("failed to get inventory from DB: %w", err)
	}

	if len(dbInventory) == 0 {
		return nil
	}

	pipe := s.client.Pipeline()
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
