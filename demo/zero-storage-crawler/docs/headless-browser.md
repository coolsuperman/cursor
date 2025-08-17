# 无头浏览器爬虫使用指南

## 概述

无头浏览器爬虫使用Chrome DevTools Protocol (CDP) 来控制Chrome浏览器，能够绕过大多数反爬虫检测，支持JavaScript渲染的动态页面。

## 特性

- **反爬虫绕过**: 模拟真实用户行为，支持完整的浏览器环境
- **JavaScript支持**: 能够执行页面中的JavaScript代码
- **自动检测**: 对特殊网站（如七麦数据、点点数据）自动启用
- **配置灵活**: 支持自定义Chrome路径、User-Agent等参数

## 系统要求

### 必需软件
- Chrome浏览器 90+ 或 Chromium浏览器
- Go 1.21+

### 推荐配置
- 内存: 4GB+
- 磁盘空间: 2GB+
- 操作系统: Linux, macOS, Windows

## 安装和配置

### 1. 安装Chrome浏览器

#### Linux (Ubuntu/Debian)
```bash
wget -q -O - https://dl.google.com/linux/linux_signing_key.pub | sudo apt-key add -
echo "deb [arch=amd64] http://dl.google.com/linux/chrome/deb/ stable main" | sudo tee /etc/apt/sources.list.d/google-chrome.list
sudo apt update
sudo apt install google-chrome-stable
```

#### macOS
```bash
# 使用Homebrew
brew install --cask google-chrome

# 或从官网下载安装包
# https://www.google.com/chrome/
```

#### Windows
从官网下载安装包: https://www.google.com/chrome/

### 2. 配置爬虫

创建配置文件 `config/crawler.json`:

```json
{
  "use_headless": true,
  "chrome_path": "/usr/bin/google-chrome-stable",
  "user_agent": "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36",
  "random_delay": true,
  "min_delay": 2000,
  "max_delay": 5000,
  "max_retries": 5,
  "retry_delay": 3
}
```

## 使用方法

### 命令行运行

#### 标准模式
```bash
make run
```

#### 无头浏览器模式
```bash
make headless
```

### Docker运行

#### 构建镜像
```bash
make docker-headless
```

#### 运行容器
```bash
make docker-run-headless
```

### 测试功能

运行测试脚本:
```bash
./test_headless.sh
```

## API使用

### 页面分析

```bash
curl -X POST http://localhost:8080/api/analyze \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.qimai.cn"}'
```

### 爬取数据

```bash
curl -X POST http://localhost:8080/api/crawl \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://www.qimai.cn",
    "rules": {
      "title": "h1",
      "content": ".content"
    },
    "config": {
      "use_headless": true
    }
  }'
```

## 配置选项

### 基本配置

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `use_headless` | bool | false | 是否使用无头浏览器 |
| `chrome_path` | string | "" | Chrome浏览器路径 |
| `user_agent` | string | Chrome 134 | 自定义User-Agent |

### 反爬虫配置

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `random_delay` | bool | true | 是否启用随机延迟 |
| `min_delay` | int | 1000 | 最小延迟(毫秒) |
| `max_delay` | int | 3000 | 最大延迟(毫秒) |
| `max_retries` | int | 3 | 最大重试次数 |
| `retry_delay` | int | 2 | 重试延迟(秒) |

## 故障排除

### 常见问题

#### 1. Chrome未找到
```
错误: 未找到Chrome浏览器
```
**解决方案**: 确保Chrome已安装并在PATH中，或指定完整路径

#### 2. 权限不足
```
错误: 无法启动Chrome进程
```
**解决方案**: 在Docker中使用 `--cap-add=SYS_ADMIN` 和 `--security-opt seccomp:unconfined`

#### 3. 内存不足
```
错误: Chrome崩溃或超时
```
**解决方案**: 增加系统内存或调整Chrome内存限制

### 调试模式

启用详细日志:
```bash
export CHROMEDP_LOG_LEVEL=debug
make headless
```

### 性能优化

1. **减少内存使用**: 设置 `--disable-gpu --disable-dev-shm-usage`
2. **提高稳定性**: 设置 `--no-sandbox --disable-web-security`
3. **优化网络**: 设置 `--disable-extensions --disable-plugins`

## 最佳实践

1. **合理设置延迟**: 避免过于频繁的请求
2. **使用代理**: 在需要时配置代理服务器
3. **监控资源**: 定期检查内存和CPU使用情况
4. **错误处理**: 实现适当的重试和降级策略

## 技术支持

如遇到问题，请检查:
1. Chrome浏览器版本和安装状态
2. 系统权限和资源限制
3. 网络连接和防火墙设置
4. 配置文件格式和参数

更多信息请参考项目README和API文档。
