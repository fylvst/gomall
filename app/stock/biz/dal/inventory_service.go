package dal

import (
	"context"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/model"
	"github.com/cloudwego/kitex/pkg/kerrors"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"log"
	"strconv"
	"strings"
	"time"
)

type InventoryService struct {
	ctx     context.Context
	db      *gorm.DB
	client  *redis.Client
	scripts map[string]*redis.Script
}

func NewInventoryService(ctx context.Context, db *gorm.DB, client *redis.Client) *InventoryService {
	s := &InventoryService{
		ctx:     ctx,
		db:      db,
		client:  client,
		scripts: make(map[string]*redis.Script),
	}

	// 加载 Lua 脚本
	s.scripts["deduct"] = redis.NewScript(`
        -- atomic_deduct.lua
		-- KEYS[1]: stock_key, KEYS[2]: locked_key, KEYS[3]: version_key
		-- ARGV[1]: sku, ARGV[2]: quantity, ARGV[3]: checkout_id, ARGV[4]: expected_version
		
		-- 检查版本号（乐观锁）
		local current_version = redis.call('GET', KEYS[3])
		if not current_version or tonumber(current_version) ~= tonumber(ARGV[4]) then
			return {false, "VERSION_MISMATCH"}
		end
		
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
		
		-- 更新版本号
		redis.call('INCR', KEYS[3])
		
		-- 记录库存操作日志（可选）
		redis.call('HSET', 'inventory:log:' .. ARGV[1], ARGV[3], 
			'deduct:' .. ARGV[2] .. ':' .. redis.call('TIME')[1])
		
		return {true, "SUCCESS", actual_available - tonumber(ARGV[2])}
    `)

	s.scripts["confirm"] = redis.NewScript(`
        -- atomic_confirm.lua
		-- KEYS[1]: stock_key, KEYS[2]: locked_key, KEYS[3]: version_key
		-- ARGV[1]: sku, ARGV[2]: quantity, ARGV[3]: checkout_id
		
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
		-- 更新版本号
		redis.call('INCR', KEYS[3])
		
		-- 记录确认日志
		redis.call('HSET', 'inventory:confirm_log:' .. ARGV[1], ARGV[3], 
			'confirm:' .. ARGV[2] .. ':' .. redis.call('TIME')[1])
		
		return {true, "CONFIRMED"}  
    `)

	s.scripts["rollback"] = redis.NewScript(`
        -- atomic_rollback.lua
		-- KEYS[1]: stock_key, KEYS[2]: locked_key, KEYS[3]: version_key
		-- ARGV[1]: sku, ARGV[2]: quantity, ARGV[3]: checkout_id
		
		local locked = tonumber(redis.call('GET', KEYS[2])) or 0
		
		if locked < tonumber(ARGV[2]) then
			return {false, "LOCKED_STOCK_INSUFFICIENT"}
		end
		
		-- 减少锁定库存（回滚）
		redis.call('DECRBY', KEYS[2], ARGV[2])
		-- 更新版本号
		redis.call('INCR', KEYS[3])
		
		-- 记录回滚日志
		redis.call('HSET', 'inventory:rollback_log:' .. ARGV[1], ARGV[3], 
			'rollback:' .. ARGV[2] .. ':' .. redis.call('TIME')[1])
		
		return {true, "ROLLBACK_SUCCESS"}
    `)

	return s
}

// 获取库存信息
func (s *InventoryService) GetInventory(productId uint32) (*model.InventoryInfo, error) {
	stockKey := fmt.Sprintf("inventory:stock:%d", productId)
	lockedKey := fmt.Sprintf("inventory:locked:%d", productId)
	versionKey := fmt.Sprintf("inventory:version:%d", productId)

	pipe := s.client.Pipeline()
	stockCmd := pipe.Get(s.ctx, stockKey)
	lockedCmd := pipe.Get(s.ctx, lockedKey)
	versionCmd := pipe.Get(s.ctx, versionKey)

	_, err := pipe.Exec(s.ctx)
	if err != nil && err != redis.Nil {
		return nil, err
	}

	stock, _ := strconv.Atoi(stockCmd.Val())
	locked, _ := strconv.Atoi(lockedCmd.Val())
	version, _ := strconv.Atoi(versionCmd.Val())

	return &model.InventoryInfo{
		ProductId:   productId,
		Stock:       int64(stock),
		LockedStock: int64(locked),
		Available:   int64(stock - locked),
		Version:     version,
	}, nil
}

// 预扣库存（下单时调用）
func (s *InventoryService) PreDeductStock(req *model.DeductRequest) (*model.DeductResult, error) {
	stockKey := fmt.Sprintf("inventory:stock:%d", req.ProductId)
	lockedKey := fmt.Sprintf("inventory:locked:%d", req.ProductId)
	versionKey := fmt.Sprintf("inventory:version:%d", req.ProductId)

	// 先获取当前版本号
	currentVersion, err := s.client.Get(s.ctx, versionKey).Int()
	if err != nil && err != redis.Nil {
		return nil, kerrors.NewBizStatusError(50000, err.Error())
	}

	result, err := s.scripts["deduct"].Run(s.ctx, s.client,
		[]string{stockKey, lockedKey, versionKey},
		strconv.FormatUint(uint64(req.ProductId), 10), strconv.FormatInt(req.Quantity, 10), req.CheckoutId, strconv.Itoa(currentVersion)).Result()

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

	availableAfter := arr[2].(int64)
	return &model.DeductResult{
		Success:        true,
		Message:        message,
		AvailableAfter: availableAfter,
	}, nil
}

// 确认扣减（支付成功时调用）
func (s *InventoryService) ConfirmDeduct(req *model.ConfirmRequest) error {
	stockKey := fmt.Sprintf("inventory:stock:%d", req.ProductId)
	lockedKey := fmt.Sprintf("inventory:locked:%d", req.ProductId)
	versionKey := fmt.Sprintf("inventory:version:%d", req.ProductId)

	result, err := s.scripts["confirm"].Run(s.ctx, s.client,
		[]string{stockKey, lockedKey, versionKey},
		strconv.FormatUint(uint64(req.ProductId), 10), strconv.FormatInt(req.Quantity, 10), req.CheckoutId).Result()

	if err != nil {
		return err
	}

	results := result.([]interface{})
	if results[0] == nil {
		return fmt.Errorf("confirm failed: %s", results[1].(string))
	}
	go s.asyncUpdateSoldStock(req.ProductId, req.Quantity)
	return nil
}

// 更新mysql中的已售库存
func (s *InventoryService) asyncUpdateSoldStock(productId uint32, quantity int64) {
	if err := s.db.Model(model.Inventory{}).
		Where("product_id = ?", productId).
		Update("sold_stock", gorm.Expr("sold_stock + ?", quantity)).
		Error; err != nil {
		klog.Infof("Failed to update sold stock for product %d: %v\n", productId, err)
	}
}

// 回滚库存（取消订单时调用）
func (s *InventoryService) RollbackDeduct(req *model.RollbackRequest) error {
	stockKey := fmt.Sprintf("inventory:stock:%d", req.ProductId)
	lockedKey := fmt.Sprintf("inventory:locked:%d", req.ProductId)
	versionKey := fmt.Sprintf("inventory:version:%d", req.ProductId)

	result, err := s.scripts["rollback"].Run(s.ctx, s.client,
		[]string{stockKey, lockedKey, versionKey},
		strconv.FormatUint(uint64(req.ProductId), 10), strconv.FormatInt(req.Quantity, 10), req.CheckoutId).Result()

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
func (s *InventoryService) StartInventorySync() {
	go func() {
		ticker := time.NewTicker(30 * time.Second) // 每30秒同步一次
		defer ticker.Stop()

		for range ticker.C {
			s.syncInventoryToDB()
		}
	}()
}

func (s *InventoryService) syncInventoryToDB() error {
	// 1. 扫描 Redis 中所有库存 Key
	var cursor uint64
	var keys []string

	for {
		var err error
		keys, cursor, err = s.client.Scan(s.ctx, cursor, "inventory:stock:*", 100).Result()
		if err != nil {
			return err
		}

		// 2. 批量同步每个 SKU
		for _, stockKey := range keys {
			id := strings.TrimPrefix(stockKey, "inventory:stock:")
			productId, _ := strconv.Atoi(id)
			if err := s.syncSingleInventory(uint32(productId)); err != nil {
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

func (s *InventoryService) syncSingleInventory(productId uint32) error {
	// 获取 Redis 中的库存数据
	stockKey := fmt.Sprintf("inventory:stock:%d", productId)
	lockedKey := fmt.Sprintf("inventory:locked:%d", productId)

	pipe := s.client.Pipeline()
	stockCmd := pipe.Get(s.ctx, stockKey)
	lockedCmd := pipe.Get(s.ctx, lockedKey)

	if _, err := pipe.Exec(s.ctx); err != nil {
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
