#!/bin/bash

# 构建facade服务
echo "Building facade service..."

# 设置环境变量
export GO_ENV=dev

# 构建二进制文件
go build -o user main.go

echo "Facade service built successfully!"

