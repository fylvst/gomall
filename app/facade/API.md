# Facade Service API 文档

## 概述

Facade服务作为API网关，为前端应用提供统一的HTTP接口，实现前后端分离架构。

## 基础信息

- **服务地址**: `http://localhost:8081`
- **API版本**: v1
- **基础路径**: `/api/v1`

## 认证

大部分API需要在请求头中携带用户ID：
```
user_id: 123
```

## API接口

### 1. 用户相关

#### 用户注册
- **URL**: `POST /api/v1/user/register`
- **描述**: 用户注册
- **请求体**:
```json
{
  "email": "user@example.com",
  "password": "password123",
  "confirm_password": "password123"
}
```
- **响应**:
```json
{
  "user_id": 123,
  "message": "注册成功"
}
```

#### 用户登录
- **URL**: `POST /api/v1/user/login`
- **描述**: 用户登录
- **请求体**:
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```
- **响应**:
```json
{
  "user_id": 123,
  "token": "jwt_token_placeholder",
  "message": "登录成功"
}
```

### 2. 产品相关

#### 获取产品列表
- **URL**: `GET /api/v1/products`
- **描述**: 获取产品列表
- **查询参数**:
  - `page`: 页码 (可选)
  - `page_size`: 每页数量 (可选)
  - `category`: 分类名称 (可选)
- **响应**:
```json
{
  "products": [
    {
      "id": 1,
      "name": "产品名称",
      "description": "产品描述",
      "picture": "/static/image/product.jpg",
      "price": 99.99,
      "categories": ["分类1", "分类2"]
    }
  ],
  "total": 100,
  "page": 1,
  "page_size": 20
}
```

#### 获取产品详情
- **URL**: `GET /api/v1/products/:id`
- **描述**: 获取产品详情
- **路径参数**:
  - `id`: 产品ID
- **响应**:
```json
{
  "product": {
    "id": 1,
    "name": "产品名称",
    "description": "产品描述",
    "picture": "/static/image/product.jpg",
    "price": 99.99,
    "categories": ["分类1", "分类2"]
  }
}
```

#### 搜索产品
- **URL**: `GET /api/v1/products/search`
- **描述**: 搜索产品
- **查询参数**:
  - `q`: 搜索关键词
- **响应**:
```json
{
  "results": [
    {
      "id": 1,
      "name": "产品名称",
      "description": "产品描述",
      "picture": "/static/image/product.jpg",
      "price": 99.99,
      "categories": ["分类1", "分类2"]
    }
  ],
  "total": 10
}
```

### 3. 购物车相关

#### 添加商品到购物车
- **URL**: `POST /api/v1/cart/items`
- **描述**: 添加商品到购物车
- **请求头**: `user_id: 123`
- **请求体**:
```json
{
  "item": {
    "product_id": 1,
    "quantity": 2
  }
}
```
- **响应**:
```json
{
  "message": "商品已添加到购物车"
}
```

#### 获取购物车
- **URL**: `GET /api/v1/cart`
- **描述**: 获取购物车
- **请求头**: `user_id: 123`
- **响应**:
```json
{
  "cart": {
    "user_id": 123,
    "items": [
      {
        "product_id": 1,
        "quantity": 2,
        "product": {
          "id": 1,
          "name": "产品名称",
          "price": 99.99
        }
      }
    ],
    "total_price": 199.98
  }
}
```

#### 清空购物车
- **URL**: `DELETE /api/v1/cart`
- **描述**: 清空购物车
- **请求头**: `user_id: 123`
- **响应**:
```json
{
  "message": "购物车已清空"
}
```

### 4. 订单相关

#### 创建订单
- **URL**: `POST /api/v1/orders`
- **描述**: 创建订单
- **请求头**: `user_id: 123`
- **请求体**:
```json
{
  "items": [
    {
      "product_id": 1,
      "quantity": 2
    }
  ],
  "shipping_address": "收货地址"
}
```
- **响应**:
```json
{
  "order_id": 456,
  "message": "订单创建成功"
}
```

#### 获取订单列表
- **URL**: `GET /api/v1/orders`
- **描述**: 获取订单列表
- **请求头**: `user_id: 123`
- **查询参数**:
  - `page`: 页码 (可选)
  - `page_size`: 每页数量 (可选)
- **响应**:
```json
{
  "orders": [
    {
      "id": 456,
      "user_id": 123,
      "items": [...],
      "status": "pending",
      "total_price": 199.98,
      "shipping_address": "收货地址",
      "created_at": 1640995200
    }
  ],
  "total": 10,
  "page": 1,
  "page_size": 20
}
```

#### 获取订单详情
- **URL**: `GET /api/v1/orders/:id`
- **描述**: 获取订单详情
- **请求头**: `user_id: 123`
- **路径参数**:
  - `id`: 订单ID
- **响应**:
```json
{
  "order": {
    "id": 456,
    "user_id": 123,
    "items": [...],
    "status": "pending",
    "total_price": 199.98,
    "shipping_address": "收货地址",
    "created_at": 1640995200
  }
}
```

### 5. 支付相关

#### 创建支付
- **URL**: `POST /api/v1/payments`
- **描述**: 创建支付
- **请求头**: `user_id: 123`
- **请求体**:
```json
{
  "order_id": 456,
  "amount": 199.98,
  "payment_method": "alipay"
}
```
- **响应**:
```json
{
  "payment_id": 789,
  "payment_url": "https://pay.example.com/pay/789",
  "message": "支付创建成功"
}
```

#### 获取支付状态
- **URL**: `GET /api/v1/payments/:id/status`
- **描述**: 获取支付状态
- **请求头**: `user_id: 123`
- **路径参数**:
  - `id`: 支付ID
- **响应**:
```json
{
  "status": "success",
  "message": "获取支付状态成功"
}
```

## 错误响应

所有API在出错时都会返回统一的错误格式：

```json
{
  "error": "错误描述",
  "details": "详细错误信息"
}
```

常见HTTP状态码：
- `200`: 成功
- `400`: 请求参数错误
- `401`: 未授权（用户未登录）
- `500`: 服务器内部错误

## 健康检查

- **URL**: `GET /ping`
- **描述**: 服务健康检查
- **响应**:
```json
{
  "ping": "pong"
}
```

