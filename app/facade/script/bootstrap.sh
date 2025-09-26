#!/bin/bash

# 启动facade服务的脚本

echo "Starting facade service..."

# 设置环境变量
export GO_ENV=dev
export SESSION_SECRET=your-secret-key-here

# 启动服务
./user

echo "Facade service started!"

