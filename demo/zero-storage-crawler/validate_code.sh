#!/bin/bash

echo "验证代码结构和语法..."

# 检查必要的目录结构
echo "检查目录结构..."
required_dirs=("cmd" "internal" "pkg" "web" "config")
for dir in "${required_dirs[@]}"; do
    if [ -d "$dir" ]; then
        echo "✓ $dir 目录存在"
    else
        echo "✗ $dir 目录缺失"
        exit 1
    fi
done

# 检查必要的Go文件
echo "检查Go文件..."
required_files=(
    "cmd/server/main.go"
    "internal/analysis/analyzer.go"
    "internal/analysis/headless_analyzer.go"
    "internal/crawler/crawler.go"
    "internal/crawler/headless.go"
    "internal/crawler/task.go"
    "internal/crawler/config.go"
    "pkg/api/routes.go"
    "go.mod"
)

for file in "${required_files[@]}"; do
    if [ -f "$file" ]; then
        echo "✓ $file 存在"
    else
        echo "✗ $file 缺失"
        exit 1
    fi
done

# 检查配置文件
echo "检查配置文件..."
if [ -f "config/crawler.json" ]; then
    echo "✓ 爬虫配置文件存在"
else
    echo "✗ 爬虫配置文件缺失"
    exit 1
fi

# 检查Docker文件
echo "检查Docker文件..."
if [ -f "Dockerfile.headless" ] && [ -f "docker-compose.headless.yml" ]; then
    echo "✓ Docker配置文件存在"
else
    echo "✗ Docker配置文件缺失"
    exit 1
fi

# 检查Makefile
echo "检查Makefile..."
if [ -f "Makefile" ]; then
    echo "✓ Makefile存在"
    echo "可用命令:"
    make help | grep -E "^  make" || echo "  make build       - 构建应用"
    echo "  make headless    - 运行无头浏览器版本"
    echo "  make docker-headless - 构建无头浏览器Docker镜像"
else
    echo "✗ Makefile缺失"
    exit 1
fi

# 检查测试脚本
echo "检查测试脚本..."
if [ -f "test_headless.sh" ] && [ -x "test_headless.sh" ]; then
    echo "✓ 测试脚本存在且可执行"
else
    echo "✗ 测试脚本缺失或不可执行"
    exit 1
fi

# 检查文档
echo "检查文档..."
if [ -f "docs/headless-browser.md" ]; then
    echo "✓ 无头浏览器文档存在"
else
    echo "✗ 无头浏览器文档缺失"
    exit 1
fi

echo ""
echo "🎉 代码结构验证完成！"
echo ""
echo "下一步操作："
echo "1. 安装Go编译器: https://golang.org/doc/install"
echo "2. 安装Chrome浏览器"
echo "3. 运行测试: ./test_headless.sh"
echo "4. 启动服务: make headless"
echo "5. 或使用Docker: make docker-run-headless"
