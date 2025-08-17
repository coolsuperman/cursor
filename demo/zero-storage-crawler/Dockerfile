FROM golang:1.21-alpine AS builder

# 设置工作目录
WORKDIR /app

# 复制go.mod和go.sum
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制源代码
COPY . .

# 构建应用
RUN CGO_ENABLED=0 GOOS=linux go build -o crawler ./cmd/server

# 使用轻量级的alpine镜像
FROM alpine:latest

# 安装ca-certificates，用于HTTPS请求
RUN apk --no-cache add ca-certificates

# 设置工作目录
WORKDIR /root/

# 从builder阶段复制编译好的应用
COPY --from=builder /app/crawler .
COPY --from=builder /app/web ./web

# 创建临时目录
RUN mkdir -p ./temp

# 暴露端口
EXPOSE 8080

# 启动命令
CMD ["./crawler"]
