-- atomic_deduct.lua
-- KEYS[1]: stock_key, KEYS[2]: locked_key, KEYS[3]: version_key
-- ARGV[1]: sku, ARGV[2]: quantity, ARGV[3]: order_id, ARGV[4]: expected_version

-- 检查版本号（乐观锁）
local current_version = redis.call('GET', KEYS[3])
if not current_version or tonumber(current_version) ~= tonumber(ARGV[4]) then
    return {false, "VERSION_MISMATCH"}
end

-- 检查可用库存
local available_stock = tonumber(redis.call('GET', KEYS[1])) or 0
local locked_stock = tonumber(redis.call('GET', KEYS[2])) or 0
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