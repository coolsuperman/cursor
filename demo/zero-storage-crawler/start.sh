#!/bin/bash

# 确保目录存在
mkdir -p temp
mkdir -p bin

# 检查Go是否安装
if ! command -v go &> /dev/null; then
    echo "错误: Go未安装。请安装Go并确保它在PATH中: https://golang.org/doc/install"
    echo "或者使用 ./run.sh 脚本，它会尝试使用预构建的二进制文件（如果存在）"
    exit 1
fi

# 检查模块初始化
if [ ! -f "go.sum" ]; then
    echo "初始化Go模块..."
    go mod tidy
    
    if [ $? -ne 0 ]; then
        echo "模块初始化失败，尝试修复导入路径..."
        find . -name "*.go" -type f -exec sed -i 's|github.com/zero-storage-crawler|zero-storage-crawler|g' {} \; 2>/dev/null || true
        go mod tidy
        
        if [ $? -ne 0 ]; then
            echo "模块初始化仍然失败，请检查错误信息。"
            exit 1
        fi
    fi
fi

# 检查代码问题
echo "检查代码问题..."
UNUSED=$(go build -gcflags="-m -l" ./... 2>&1 | grep "declared but not used")
if [ ! -z "$UNUSED" ]; then
    echo "警告: 发现未使用的变量:"
    echo "$UNUSED"
    echo "这些问题可能导致构建失败，是否继续? (y/n)"
    read -r answer
    if [ "$answer" != "y" ]; then
        echo "已取消启动。"
        exit 1
    fi
fi

# 启动服务
echo "启动零存储爬虫服务..."
go run ./cmd/server/main.go

# 检查启动结果
if [ $? -ne 0 ]; then
    echo "服务启动失败，请检查错误信息。"
    echo "您也可以尝试使用以下命令构建并运行:"
    echo "go build -o bin/crawler ./cmd/server && ./bin/crawler"
    exit 1
fi