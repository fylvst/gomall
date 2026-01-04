-- atomic_confirm.lua
-- KEYS[1]: stock_key, KEYS[2]: locked_key, KEYS[3]: version_key
-- ARGV[1]: sku, ARGV[2]: quantity, ARGV[3]: order_id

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