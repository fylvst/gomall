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

设计并落地MySQL→Debezium CDC→Kafka→Elasticsearch数据同步链路，实现商品数据变更到索引更新的最终一致性，支撑商品模糊检索与多条件搜索。
在库存服务中使用Redis+Lua实现原子扣减，避免并发超卖；结合预扣/确认/回滚流程完善库存闭环。
下单链路采用Kafka 异步化模式，保障消息“至少一次”投递下的幂等消费，降低消息丢失与重复消费风险。(至少一次：同步发送，重试机制)
通过RocketMQ延迟消息 实现订单超时自动取消，并联动库存回滚，减少未支付订单对库存的长期占用。
构建多层缓存策略：热点商品缓存+随机 TTL 防雪崩，singleflight + 逻辑过期防击穿，提升高峰期查询稳定性与响应速度。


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

秒杀：
查询redis中是否已有订单，防止重复下单
预扣库存
mq异步下单