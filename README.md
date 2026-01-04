2025/12/29
实现了下单功能，包括payment调用alipay接口，cart清空购物车，stock锁定库存、order创建订单
下单成功后，payment、order修改对应的状态，stock确定扣减
2025/12/30
todo:下单过程中，实现异步email通知

重新生成微服务代码，rpc_gen目录下运行
```shell
kitex -module github.com/cloudwego/biz-demo/gomall/rpc_gen -I ../idl ../idl/checkout.proto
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
技术栈：
- Go
- Kitex
- Hertz
- MySQL
- Redis
- ES
- Zap
- consul
功能点：
- 登录、登出
- 商品查询
- 购物车查看
- 添加商品
- 下单
- 取消订单
项目描述：
基于kitex、hertz开发的前后端分离的微服务电商系统，由gateway、checkout、product、order、stock、user等微服务组成，实现了用户认证、异步订单、商品检索、ai智能搜索等功能。
技术点：
elasticsearch实现商品模糊查询
checkout服务实现异步下单，下单、支付、库存全通过 Kafka 异步消息，实现快速响应，避免同步调用链阻塞 ，通过ManualAck机制确保消息不丢失，通过checkout_id确保幂等性
Redis+Lus库存扣减，保证原子性，定时同步到MySQL数据库
