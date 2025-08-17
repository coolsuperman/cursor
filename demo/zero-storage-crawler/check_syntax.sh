#!/bin/bash

echo "检查Go代码语法..."

# 检查Go是否安装
if ! command -v go &> /dev/null; then
    echo "⚠️  Go未安装，跳过语法检查"
    echo "请安装Go: https://golang.org/doc/install"
    exit 0
fi

echo "✓ Go已安装: $(go version)"

# 检查go.mod文件
echo "检查go.mod文件..."
if [ -f "go.mod" ]; then
    echo "✓ go.mod文件存在"
    
    # 检查模块名称
    module_name=$(grep "^module" go.mod | awk '{print $2}')
    echo "  模块名称: $module_name"
    
    # 检查Go版本
    go_version=$(grep "^go" go.mod | awk '{print $2}')
    echo "  Go版本: $go_version"
else
    echo "✗ go.mod文件缺失"
    exit 1
fi

# 检查依赖
echo "检查依赖..."
go mod tidy
if [ $? -eq 0 ]; then
    echo "✓ 依赖检查通过"
else
    echo "✗ 依赖检查失败"
    exit 1
fi

# 检查语法
echo "检查Go代码语法..."
echo "检查internal/analysis包..."
go build -o /dev/null ./internal/analysis
if [ $? -eq 0 ]; then
    echo "✓ internal/analysis包语法正确"
else
    echo "✗ internal/analysis包语法错误"
    exit 1
fi

echo "检查internal/crawler包..."
go build -o /dev/null ./internal/crawler
if [ $? -eq 0 ]; then
    echo "✓ internal/crawler包语法正确"
else
    echo "✗ internal/crawler包语法错误"
    exit 1
fi

echo "检查pkg/api包..."
go build -o /dev/null ./pkg/api
if [ $? -eq 0 ]; then
    echo "✓ pkg/api包语法正确"
else
    echo "✗ pkg/api包语法错误"
    exit 1
fi

echo "检查cmd/server包..."
go build -o /dev/null ./cmd/server
if [ $? -eq 0 ]; then
    echo "✓ cmd/server包语法正确"
else
    echo "✗ cmd/server包语法错误"
    exit 1
fi

# 尝试构建整个项目
echo "尝试构建整个项目..."
go build -o /dev/null ./cmd/server
if [ $? -eq 0 ]; then
    echo "🎉 项目构建成功！"
else
    echo "✗ 项目构建失败"
    exit 1
fi

echo ""
echo "✅ 所有语法检查通过！"
echo ""
echo "下一步操作："
echo "1. 启动服务: make run"
echo "2. 启动无头浏览器版本: make headless"
echo "3. 运行测试: make test"
echo "4. 使用Docker: make docker-run-headless"
