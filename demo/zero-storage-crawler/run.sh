#!/bin/bash

# 检查是否存在预构建的可执行文件
if [ -f "./bin/crawler" ]; then
    echo "启动零存储爬虫服务..."
    ./bin/crawler
else
    # 检查Go是否安装
    if command -v go &> /dev/null; then
        echo "未找到预构建的可执行文件，但检测到Go环境。尝试构建并运行..."
        
        # 创建必要的目录
        mkdir -p bin
        mkdir -p temp
        
        # 检查模块初始化
        if [ ! -f "go.sum" ]; then
            echo "初始化Go模块..."
            go mod tidy
        fi
        
        # 修复可能的导入路径问题
        echo "检查并修复导入路径..."
        find . -name "*.go" -type f -exec sed -i 's|github.com/zero-storage-crawler|zero-storage-crawler|g' {} \; 2>/dev/null || true
        
        # 构建应用
        echo "构建应用..."
        go build -o bin/crawler ./cmd/server
        
        if [ $? -eq 0 ]; then
            echo "构建成功，启动服务..."
            ./bin/crawler
        else
            echo "构建失败，尝试修复常见问题..."
            
            # 检查未使用的变量
            echo "检查未使用的变量..."
            UNUSED=$(go build -gcflags="-m -l" ./... 2>&1 | grep "declared but not used")
            if [ ! -z "$UNUSED" ]; then
                echo "发现未使用的变量，请修复以下问题:"
                echo "$UNUSED"
            fi
            
            echo "请修复上述问题后重新运行。"
            exit 1
        fi
    else
        echo "错误: 未找到预构建的可执行文件，且未安装Go。"
        echo "请执行以下操作之一:"
        echo "1. 安装Go: https://golang.org/doc/install"
        echo "2. 获取预构建的可执行文件并放在 ./bin/crawler"
        echo "3. 使用Docker运行: docker-compose up -d"
        exit 1
    fi
fi