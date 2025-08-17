.PHONY: build clean run test check-go check-imports fix-imports headless docker-headless

# 默认目标
all: build

# 检查Go是否安装
check-go:
	@which go > /dev/null 2>&1 || (echo "错误: 未找到Go。请安装Go并确保它在PATH中: https://golang.org/doc/install" && exit 1)
	@echo "Go已安装: $$(go version)"

# 检查导入路径
check-imports: check-go
	@echo "检查导入路径..."
	@go list -f '{{.ImportPath}} {{.Imports}}' ./... | grep -v "vendor" || true

# 修复导入路径
fix-imports: check-go
	@echo "修复导入路径..."
	@find . -name "*.go" -type f -exec sed -i 's|github.com/zero-storage-crawler|zero-storage-crawler|g' {} \;

# 构建应用
build: check-go
	@echo "构建零存储爬虫服务..."
	@go build -o bin/crawler ./cmd/server

# 运行应用
run: check-go
	@echo "启动零存储爬虫服务..."
	@go run ./cmd/server/main.go || (echo "运行失败。请确保已初始化项目并安装依赖: make init && make deps" && exit 1)

# 运行无头浏览器版本
headless: check-go
	@echo "启动支持无头浏览器的爬虫服务..."
	@go run ./cmd/server/main.go --headless || (echo "运行失败。请确保已初始化项目并安装依赖: make init && make deps" && exit 1)

# 清理构建产物
clean:
	@echo "清理构建产物..."
	@rm -rf bin/
	@rm -rf temp/

# 运行测试
test: check-go
	@echo "运行测试..."
	@go test -v ./...

# 运行测试覆盖率
cover: check-go
	@echo "运行测试覆盖率分析..."
	@go test -cover ./...

# 创建临时目录
init:
	@echo "初始化项目..."
	@mkdir -p bin
	@mkdir -p temp

# 安装依赖
deps: check-go
	@echo "安装依赖..."
	@go mod tidy

# 使用本地脚本运行（不需要Go环境）
run-script:
	@echo "使用脚本启动零存储爬虫服务..."
	@if [ -f "./bin/crawler" ]; then \
		./bin/crawler; \
	else \
		echo "错误: 未找到可执行文件。请先构建项目: make build"; \
		exit 1; \
	fi

# 构建无头浏览器Docker镜像
docker-headless:
	@echo "构建支持无头浏览器的Docker镜像..."
	@docker build -f Dockerfile.headless -t zero-storage-crawler:headless .

# 运行无头浏览器Docker容器
docker-run-headless: docker-headless
	@echo "启动支持无头浏览器的Docker容器..."
	@docker-compose -f docker-compose.headless.yml up -d

# 检查代码问题
check: check-go
	@echo "检查代码问题..."
	@go vet ./... || true
	@echo "检查未使用的变量..."
	@go build -gcflags="-m -l" ./... 2>&1 | grep "declared but not used" || true

# 帮助信息
help:
	@echo "零存储爬虫服务 Makefile"
	@echo ""
	@echo "可用命令:"
	@echo "  make build       - 构建应用"
	@echo "  make run         - 运行应用（需要Go环境）"
	@echo "  make headless    - 运行无头浏览器版本"
	@echo "  make run-script  - 运行已构建的应用（不需要Go环境）"
	@echo "  make clean       - 清理构建产物"
	@echo "  make test        - 运行测试"
	@echo "  make cover       - 运行测试覆盖率分析"
	@echo "  make init        - 初始化项目目录"
	@echo "  make deps        - 安装依赖"
	@echo "  make check-go    - 检查Go环境"
	@echo "  make check       - 检查代码问题"
	@echo "  make check-imports - 检查导入路径"
	@echo "  make fix-imports - 修复导入路径"
	@echo "  make docker-headless - 构建无头浏览器Docker镜像"
	@echo "  make docker-run-headless - 运行无头浏览器Docker容器"
	@echo "  make help        - 显示帮助信息"
	@echo ""
	@echo "如果遇到 'go: No such file or directory' 错误，请安装Go: https://golang.org/doc/install"