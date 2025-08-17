#!/bin/bash

echo "测试无头浏览器爬虫功能..."

# 检查Chrome是否安装
if command -v google-chrome &> /dev/null; then
    echo "✓ Chrome已安装: $(google-chrome --version)"
elif command -v chromium-browser &> /dev/null; then
    echo "✓ Chromium已安装: $(chromium-browser --version)"
else
    echo "✗ 未找到Chrome或Chromium浏览器"
    echo "请安装Chrome浏览器: https://www.google.com/chrome/"
    exit 1
fi

# 检查Go是否安装
if ! command -v go &> /dev/null; then
    echo "✗ 未找到Go编译器"
    echo "请安装Go: https://golang.org/doc/install"
    exit 1
fi

echo "✓ Go已安装: $(go version)"

# 安装依赖
echo "安装依赖..."
go mod tidy

# 构建项目
echo "构建项目..."
go build -o bin/crawler ./cmd/server

if [ $? -eq 0 ]; then
    echo "✓ 构建成功"
else
    echo "✗ 构建失败"
    exit 1
fi

# 测试无头浏览器功能
echo "测试无头浏览器功能..."
echo "启动服务进行测试..."

# 在后台启动服务
./bin/crawler &
SERVER_PID=$!

# 等待服务启动
sleep 5

# 测试分析功能
echo "测试页面分析功能..."
curl -s -X POST http://localhost:8080/api/analyze \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.example.com"}' | jq '.'

# 停止服务
kill $SERVER_PID

echo "测试完成！"
