-- atomic_rollback.lua
-- KEYS[1]: stock_key, KEYS[2]: locked_key, KEYS[3]: version_key
-- ARGV[1]: sku, ARGV[2]: quantity, ARGV[3]: order_id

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