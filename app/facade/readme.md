# Facade Service

这是一个前后端分离的API网关服务，为前端应用提供统一的HTTP接口，并调用后端微服务。

## 功能特性

- **统一API接口**: 为前端提供RESTful API接口
- **微服务集成**: 调用用户、产品、购物车、订单、支付等微服务
- **请求路由**: 根据业务模块路由到对应的微服务
- **错误处理**: 统一的错误处理和响应格式
- **监控支持**: 集成Prometheus监控和链路追踪

## API接口

### 用户相关
- `POST /api/v1/user/register` - 用户注册
- `POST /api/v1/user/login` - 用户登录

### 产品相关
- `GET /api/v1/products` - 获取产品列表
- `GET /api/v1/products/:id` - 获取产品详情
- `GET /api/v1/products/search` - 搜索产品

### 购物车相关
- `POST /api/v1/cart/items` - 添加商品到购物车
- `GET /api/v1/cart` - 获取购物车
- `DELETE /api/v1/cart` - 清空购物车

### 订单相关
- `POST /api/v1/orders` - 创建订单
- `GET /api/v1/orders` - 获取订单列表
- `GET /api/v1/orders/:id` - 获取订单详情

### 支付相关
- `POST /api/v1/payments` - 创建支付
- `GET /api/v1/payments/:id/status` - 获取支付状态

## 配置

服务配置文件位于 `conf/` 目录下，支持不同环境的配置：
- `dev/conf.yaml` - 开发环境
- `test/conf.yaml` - 测试环境
- `online/conf.yaml` - 生产环境

## 启动服务

1. 构建服务：
```bash
chmod +x build.sh
./build.sh
```

2. 启动服务：
```bash
chmod +x script/bootstrap.sh
./script/bootstrap.sh
```

## 环境变量

- `GO_ENV`: 运行环境 (dev/test/online)
- `SESSION_SECRET`: 会话密钥

## 依赖服务

facade服务依赖以下微服务：
- user-service (用户服务)
- product-service (产品服务)
- cart-service (购物车服务)
- order-service (订单服务)
- payment-service (支付服务)
- checkout-service (结算服务)
- email-service (邮件服务)

## 架构说明

facade服务作为API网关，采用以下架构：
1. **HTTP层**: 接收前端HTTP请求
2. **路由层**: 根据URL路径路由到对应的处理器
3. **业务层**: 处理业务逻辑和数据转换
4. **RPC层**: 调用后端微服务
5. **响应层**: 统一格式化响应数据

这种架构实现了前后端分离，前端只需要调用facade服务的HTTP接口，而不需要直接与多个微服务交互。

