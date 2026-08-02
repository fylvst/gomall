curl.exe -i -X POST -H "Accept:application/json" -H "Content-Type:application/json" `
  http://localhost:8083/connectors/ `
-d '{
"name": "my-mysql-connector",
"config": {
"connector.class": "io.debezium.connector.mysql.MySqlConnector",
"database.hostname": "mysql",
"database.port": "3306",
"database.user": "root",
"database.password": "root",
"database.server.id": "12345",
"topic.prefix": "myapp",
"database.include.list": "checkout,product",
"table.include.list": "checkout.order_outbox,product.product",
"schema.history.internal.kafka.bootstrap.servers": "kafka:9092",
"schema.history.internal.kafka.topic": "schema-changes.myapp",
"snapshot.mode": "initial",
"decimal.handling.mode": "string"
}
}'

curl http://localhost:8083/connectors/my-mysql-connector/status
curl.exe -i -X POST -H "Content-Type:application/json" http://localhost:8083/connectors/ -d "@connector.json"
curl.exe -X DELETE http://localhost:8083/connectors/my-mysql-connector


重新生成微服务代码，rpc_gen目录下运行
```shell
kitex -module github.com/cloudwego/biz-demo/gomall/rpc_gen -I ../idl ../idl/order.proto
```

重新生成facade代码，idl/facade目录下运行
```shell
hz model -module github.com/cloudwego/biz-demo/gomall/app/facade -I ../../idl -idl idl/facade/product_page.proto
hz model -module github.com/cloudwego/biz-demo/gomall/app/facade -I ../../idl -idl checkout_page.proto -out_dir ../../app/facade
```
ngrok启动内网穿透
```shell
ngrok http 8081
```
项目描述：
基于 Kitex + Hertz 构建的微服务电商系统，包含 gateway / user / product / cart / checkout / order / stock 等核心服务，支持用户认证、购物车结算、秒杀下单、商品检索与 AI 智能搜索。
系统面向高并发交易场景，重点保障库存一致性、订单链路可靠性与检索实时性。

1. 设计并落地MySQL→Debezium CDC→Kafka→Elasticsearch数据同步链路，实现商品数据变更到索引更新的最终一致性，支撑商品模糊检索与多条件搜索。 
2. 在库存服务中使用Redis+Lua实现原子扣减，避免并发超卖；结合预扣/确认/回滚流程完善库存闭环。 
3. 引入Kafka对下单链路进行异步解耦，将接口响应延迟从80ms降低至40ms；在“至少一次”语义下通过业务幂等设计保证消息重复消费安全。
4. 通过RocketMQ延迟消息实现订单超时自动取消，并联动库存回滚，减少未支付订单对库存的长期占用。 
5. 构建多层缓存策略：热点商品缓存+随机TTL防雪崩，singleflight+逻辑过期防击穿，提升高峰期查询稳定性与响应速度，查询延迟从50ms降低到30ms。


todo: RocketMQ实现订单超时自动取消 分布式事务一致性
随想：
- 通过jaeger分析出，checkout服务慢的原因主要在于kafka消息同步发送导致的
- mock checkout服务时facade的span中checkout服务不到1ms，但checkout前后有30ms的空白，这些空白是由middleware导致的

购物车结算：
1.调用 cart 服务获取商品列表（含商品 ID、数量）
2.调用 product 服务获取当前价格（或使用购物车中已快照的价格）
3.同步调用 order 服务创建“待支付”订单（含商品明细、总价、用户 ID 等），获得订单号
4.调用 stock 服务预扣库存（关联订单号，设置 TTL）
5.调用 payment 服务发起支付（传入订单号、金额），获取支付 URL
6.Kafka 消费者处理：
email 服务：发送支付成功通知

## 可能的面试问题
### 预扣库存以后，redis和MySQL怎么同步
1. 预扣库存后不直接更新MySQL
2. 当用户支付订单后，发一条MQ，库存服务更新数据库库存
3. 当用户取消订单后，发一条MQ，redis回滚库存，不用更新数据库

这样能够避免每次预扣和回滚都更新数据库，降低DB压力
### 

## 缓存一致性解决方案
### 先更新缓存再更新数据库
可能会不一致：
1. a更新缓存
2. b更新缓存
3. b更新数据库
4. a更新数据库
### 先更新数据库再更新缓存
与上面的情况类似
### 先删除缓存再更新数据库
不一致的情况：
1. a删除缓存
2. b读取缓存发现没有
3. b读取数据库更新缓存
4. a更新数据库
缓存永远不一致
### 先更新数据库再删除缓存
1. a更新数据库
2. b从缓存查到旧数据
3. a删除缓存

问题：
1. 这种方式下只有在a更新完数据库后删除缓存前会有不一致的情况，有短暂的不一致（可接受）
2.**但是**在集群场景下，在a删除缓存**后**，主库的数据同步到从库**前**，请求c发现缓存中没有数据，c从**从库**中读取并写入缓存
### 延迟双删
1. 先删除缓存
2. 在更新数据库
3. 等X毫秒再删一次缓存

但是：
1. 能解决上一种方案的问题1，无法解决问题2
2. 而且还有新问题：怎么确定延迟的时长？
### 版本号（终极方案）
给数据库加上一列version
1. a使用乐观锁更新数据库
2. b使用乐观锁更新数据库
3. b带着版本号更新缓存
4. a带着版本号更新缓存，发现自己的版本号比缓存中的更低，更新失败
5. 谁更新数据库就顺带更新缓存，不会受到MySQL主从不一致的影响

> 乐观锁使用方法
> 1. 数据库有一列是版本号version
> 2. 更新时，先查出版本号versionId
> 3. 再update XXX where id = xx and version = versionId
> 4. 通过返回的受影响的行数来判断是否更新成功