# 零存储爬虫服务

基于Golang的零存储爬虫服务，实现用户两步操作：URL提交 → 智能页面分析 → 规则配置 → 内存爬取 → CSV生成 → 结果展示下载

## 核心特点

- **零存储原则**：所有数据处理在内存中完成，不依赖数据库
- **内存沙箱**：每个爬取会话独立内存空间，确保资源隔离
- **智能分析**：自动识别页面元素结构，推荐爬取规则
- **规则引擎**：灵活的三层规则结构（选择器、过滤条件、格式转换）
- **安全防护**：输入消毒、敏感数据过滤、访问频率控制

## 系统架构

系统由多个协作模块组成，遵循"内存计算+零存储"核心原则：

```mermaid
graph LR
    A[前端界面] --> B[API网关]
    B --> C[分析引擎]
    B --> D[爬取引擎]
    D --> E[内存沙箱]
    E --> F[CSV生成器]
    F --> G[文件服务]
    G --> A
```

## 功能模块

### 前端交互流

- **第一阶段界面**：URL输入表单、智能加载动画、分析结果可视化展示
- **规则配置台**：动态生成的元素选择器、规则组合面板、实时匹配预览窗
- **结果展示层**：数据表格预览、分页控制器、动态下载按钮

### 用户界面流程

用户交互分为三个主要阶段：

```mermaid
graph TD
    subgraph "第一阶段: URL分析"
        A1[URL输入表单] --> A2[智能加载动画]
        A2 --> A3[分析结果可视化]
    end
    
    subgraph "第二阶段: 规则配置"
        B1[元素选择器列表] --> B2[规则组合面板]
        B2 --> B3[实时匹配预览]
    end
    
    subgraph "第三阶段: 结果展示"
        C1[爬取进度指示器] --> C2[数据表格预览]
        C2 --> C3[CSV下载按钮]
    end
    
    A3 --> B1
    B3 --> C1
```

### 后端服务流

- **分析引擎**：HTML结构解析器、自动元素分类器、选择器推荐引擎
- **爬取执行器**：规则解释器、内存隔离沙箱、分块处理控制器
- **输出服务**：动态CSV生成器、时效性下载链接生成、自动清理调度

### 关键处理流程

详细的请求处理时序图：

```mermaid
sequenceDiagram
    用户->>前端: 提交URL
    前端->>分析引擎: 页面请求
    分析引擎->>前端: 元素分类报告
    用户->>前端: 配置规则
    前端->>爬取引擎: 规则集+URL
    爬取引擎->>内存沙箱: 初始化会话
    loop 分块处理
        内存沙箱->>目标网站: 请求分块
        目标网站-->>内存沙箱: HTML响应
        内存沙箱->>规则解释器: 应用规则
        规则解释器->>结果聚合: 有效数据
    end
    结果聚合->>CSV生成器: 转换格式
    CSV生成器->>文件服务: 临时存储
    文件服务->>前端: 下载链接
    前端->>用户: 展示结果和下载按钮
```

## 技术实现要点

### 内存管理

- **沙箱隔离**：每个会话独立内存空间
- **分块机制**：每页处理不超过1000元素
- **熔断策略**：内存超阈值自动降级

### 无头浏览器支持

- **Chrome DevTools Protocol**: 使用CDP控制Chrome浏览器
- **反爬虫绕过**: 模拟真实用户行为，支持JavaScript渲染
- **自动检测**: 对特殊网站（如七麦数据、点点数据）自动启用
- **配置灵活**: 支持自定义Chrome路径、User-Agent等参数

### 规则引擎

- **三层结构**：
  - 元素选择层（CSS/XPath）
  - 过滤条件层（包含/排除规则）
  - 格式转换层（数据类型处理）
- **验证机制**：实时规则测试接口

### 爬取优化

- **并发控制**：goroutine池管理
- **动态UA**：自动轮换User-Agent
- **超时处理**：分级超时机制（连接/读取）

### 安全防护

- **输入消毒**：URL/规则校验
- **敏感过滤**：自动屏蔽隐私数据
- **访问限制**：IP请求频率控制

## 快速开始

### 环境要求

- Go 1.18+（可选，使用预构建二进制文件或Docker可不需要）
- 现代浏览器（Chrome, Firefox, Edge等）
- 可选：Docker 和 Docker Compose

### 使用运行脚本（推荐）

最简单的方式是使用提供的运行脚本：

```bash
# 添加执行权限
chmod +x run.sh

# 运行服务
./run.sh
```

这个脚本会自动检查环境并选择合适的方式启动服务。

### 使用Makefile运行

项目提供了Makefile，可以使用以下命令：

```bash
# 检查Go环境
make check-go

# 初始化项目
make init

# 安装依赖
make deps

# 构建项目
make build

# 运行服务（需要Go环境）
make run

# 运行已构建的应用（不需要Go环境）
make run-script

# 运行测试
make test

# 清理项目
make clean
```

### 直接运行

1. 克隆代码库
   ```bash
   git clone https://github.com/yourusername/zero-storage-crawler.git
   cd zero-storage-crawler
   ```

2. 构建项目
   ```bash
   go build -o bin/crawler ./cmd/server
   ```

3. 运行服务
   ```bash
   ./bin/crawler
   ```

### 使用Docker运行

1. 构建并运行Docker容器
   ```bash
   docker build -t zero-storage-crawler .
   docker run -p 8080:8080 zero-storage-crawler
   ```

2. 或使用Docker Compose
   ```bash
   docker-compose up -d
   ```

3. 访问Web界面
   ```
   http://localhost:8080
   ```

## 常见问题解决

### 1. `make: go: No such file or directory`

这个错误表示系统找不到Go命令。解决方法：

- 安装Go：访问 https://golang.org/doc/install 并按照指南安装
- 确保Go在PATH中：在终端运行 `go version` 检查安装
- 使用不需要Go的方式运行：
  - 如果有预构建的二进制文件：`./bin/crawler`
  - 使用Docker：`docker-compose up -d`
  - 使用运行脚本：`./run.sh`

### 2. 找不到依赖包

如果遇到依赖包错误，请确保已经初始化Go模块并下载依赖：

```bash
go mod init zero-storage-crawler
go mod tidy
```

### 3. 端口被占用

如果8080端口已被占用，可以通过以下方式修改：

- 编辑 `config.json` 文件中的 `port` 字段
- 或设置环境变量：`export PORT=8081`

## 使用指南

### 基本爬取流程

1. 在首页输入目标URL，点击"分析页面"
2. 在分析结果中选择需要爬取的元素，配置规则
3. 点击"开始爬取"，等待任务完成
4. 查看结果预览，点击"下载CSV"获取完整数据

### 登录功能使用

对于需要登录才能访问的网站，系统提供了安全的登录流程：

1. 在首页切换到"需要登录的网站"模式
2. 输入目标网站的登录页URL，点击"前往登录"
3. 在弹出的安全登录代理页面完成登录
4. 登录成功后，系统会自动存储登录凭证并返回
5. 使用获得的会话ID进行后续爬取操作

**安全特性：**
- 登录凭证仅在内存中临时存储，不会被持久化
- 会话30分钟后自动过期
- 凭证与源IP绑定，防止盗用
- 使用HMAC签名验证，防止篡改

**会话复用：**
可以在首页输入已有的会话ID，检查其状态并复用于新的爬取任务。

**登录流程图：**

```mermaid
sequenceDiagram
    participant User as 用户
    participant Frontend as 前端界面
    participant Gateway as 登录网关
    participant Session as 会话管理器
    participant Target as 目标网站
    participant Crawler as 爬虫引擎

    User->>Frontend: 1. 提交登录页URL
    Frontend->>Gateway: 2. 请求初始化登录
    Gateway->>Session: 3. 创建会话
    Session-->>Gateway: 4. 返回会话ID
    Gateway-->>Frontend: 5. 返回登录代理URL
    Frontend->>User: 6. 显示"前往登录"按钮
    
    User->>Frontend: 7. 点击登录按钮
    Frontend->>Target: 8. 重定向到登录代理页
    User->>Target: 9. 输入登录凭证
    Target-->>Gateway: 10. 提交登录表单
    Gateway->>Session: 11. 存储登录凭证
    Gateway-->>Frontend: 12. 登录成功通知
    Frontend->>User: 13. 显示会话ID
    
    User->>Frontend: 14. 提交爬取请求(带会话ID)
    Frontend->>Crawler: 15. 发送爬取任务
    Crawler->>Session: 16. 获取认证凭证
    Session-->>Crawler: 17. 返回凭证
    Crawler->>Target: 18. 带认证请求目标网站
    Target-->>Crawler: 19. 返回认证后内容
    Crawler-->>Frontend: 20. 返回爬取结果
    Frontend->>User: 21. 显示数据和下载链接
```

## 配置选项

可通过`config.json`文件配置以下参数：

```json
{
  "port": "8080",
  "debug": true,
  "temp_dir": "./temp",
  "max_items": 10000,
  "timeouts": {
    "connect": 10,
    "read": 30,
    "write": 30,
    "idle": 60
  },
  "limits": {
    "max_concurrency": 10,
    "max_memory_mb": 512,
    "file_expiry_sec": 900
  }
}
```

## API参考

### 基础API

#### 1. 分析页面

**请求**
```
POST /api/analyze
```
```json
{
  "url": "https://example.com"
}
```

**响应**
```json
{
  "status": "success",
  "elements": {
    "text": [".article", "#content"],
    "links": [".nav > a"],
    "images": [".gallery img"]
  }
}
```

#### 2. 执行爬取

**请求**
```
POST /api/crawl
```
```json
{
  "url": "https://example.com",
  "rules": {
    "title": {
      "selector": "h1",
      "type": "text"
    },
    "content": {
      "selector": ".article",
      "type": "html"
    }
  },
  "config": {
    "max_concurrent": 5,
    "timeout": 30
  },
  "session_id": "optional-auth-session-id"  // 可选，用于认证爬取
}
```

**响应**
```json
{
  "status": "accepted",
  "task_id": "12345abcde",
  "message": "爬取任务已启动"
}
```

#### 3. 获取任务状态

**请求**
```
GET /api/status/:id
```

**响应**
```json
{
  "status": "completed",
  "progress": 100,
  "file_id": "output_12345",
  "stats": {
    "total_items": 247,
    "time_elapsed": "3.2s",
    "memory_usage_mb": 45.6
  }
}
```

#### 4. 下载结果

**请求**
```
GET /api/download/:id
```

**响应**
直接返回CSV文件下载

### 登录相关API

#### 1. 初始化登录

**请求**
```
POST /api/login-init
```
```json
{
  "url": "https://example.com/login"
}
```

**响应**
```json
{
  "status": "success",
  "login_url": "http://localhost:8080/api/login-proxy?target=aHR0cHM6Ly9leGFtcGxlLmNvbS9sb2dpbg==&session=abcde12345&timestamp=1626789012&signature=xyz123",
  "session_id": "abcde12345",
  "expires_at": 1626789912
}
```

#### 2. 登录代理页

**请求**
```
GET /api/login-proxy?target=...&session=...&timestamp=...&signature=...
```

**响应**
返回登录代理页HTML

#### 3. 认证回调

**请求**
```
POST /api/auth-callback
```
```json
{
  "session_id": "abcde12345",
  "cookies": [
    {"name": "session", "value": "xyz123", "domain": "example.com"}
  ],
  "tokens": {
    "authorization": "Bearer token123"
  },
  "success": true
}
```

**响应**
```json
{
  "success": true,
  "message": "登录成功",
  "redirect_url": "/login-success?session_id=abcde12345"
}
```

#### 4. 检查登录状态

**请求**
```
GET /api/login-status/:id
```

**响应**
```json
{
  "status": "success",
  "logged_in": true,
  "expires_at": 1626789912,
  "remaining_seconds": 1800
}
```

## 开发

### 项目结构

```
zero-storage-crawler/
├── cmd/                    # 命令行入口
│   └── server/             # 服务器入口
├── internal/               # 内部包
│   ├── analysis/           # 分析引擎
│   ├── crawler/            # 爬取引擎
│   │   ├── task.go         # 任务管理
│   │   ├── crawler.go      # 爬取实现
│   │   ├── csv.go          # CSV生成
│   │   └── auth.go         # 认证支持
│   ├── login/              # 登录模块
│   │   ├── session.go      # 会话管理
│   │   ├── gateway.go      # 登录网关
│   │   └── injector.go     # 认证注入
│   ├── sandbox/            # 内存沙箱
│   └── fileservice/        # 文件服务
├── pkg/                    # 公共包
│   ├── api/                # API处理
│   │   ├── routes.go       # 基础路由
│   │   └── login_routes.go # 登录路由
│   ├── config/             # 配置
│   └── utils/              # 工具函数
├── web/                    # Web资源
│   ├── static/             # 静态资源
│   │   ├── css/            # 样式表
│   │   ├── js/             # JavaScript
│   │   └── img/            # 图片资源
│   └── templates/          # 模板
│       ├── index.html      # 主页面
│       ├── login_success.html # 登录成功页
│       └── error.html      # 错误页面
├── Makefile                # 构建脚本
├── run.sh                  # 智能运行脚本
├── start.sh                # 启动脚本
├── Dockerfile              # Docker配置
├── docker-compose.yml      # Docker Compose配置
└── README.md               # 项目说明
```

## 异常处理策略

1. **网络错误**
   - 自动重试机制（最多3次）
   - 分级超时设置（10s/30s/60s）

2. **内存溢出**
   - 实时监控告警
   - 优雅降级（抽样处理）

3. **规则失效**
   - 容错解析模式
   - 详细错误日志

## 测试验证要求

1. **兼容性矩阵**：
   - 静态页面（HTML4/HTML5）
   - 动态内容（基础JS渲染）
   - 编码类型（UTF-8/GBK）

2. **压力测试**：
   - 连续10次爬取任务
   - 百万级数据项处理
   - 内存泄漏检测

3. **用户场景**：
   - 新闻文章提取
   - 产品目录抓取
   - 图片链接收集

## 执行优先级指南

1. **核心路径优先**：
   - URL提交 → 页面分析 → 规则执行 → CSV下载
   
2. **关键增强次之**：
   - 智能元素识别
   - 规则验证工具
   - 大文件分块处理
   
3. **体验优化最后**：
   - 拖拽规则生成器
   - 实时进度显示
   - 数据预览悬浮窗

## 原始需求文档

以下是项目的原始需求描述：

```
#### 核心目标
创建一个基于Golang的零存储爬虫服务，实现用户两步操作：
1. URL提交 → 智能页面分析 → 规则配置界面
2. 规则执行 → 内存爬取 → CSV生成 → 结果展示下载

#### 系统架构要求
前端界面 → API网关 → 分析引擎/爬取引擎 → 内存沙箱 → CSV生成器 → 文件服务 → 前端界面

#### 功能模块拆解
**1. 前端交互流**
- 第一阶段界面：
  - URL输入表单（带验证）
  - 智能加载动画
  - 分析结果可视化展示
- 规则配置台：
  - 动态生成的元素选择器
  - 规则组合面板（AND/OR逻辑）
  - 实时匹配预览窗
- 结果展示层：
  - 数据表格预览
  - 分页控制器
  - 动态下载按钮

**2. 后端服务流**
- 分析引擎：
  - HTML结构解析器
  - 自动元素分类器（文本/媒体/链接/结构化数据）
  - 选择器推荐引擎
- 爬取执行器：
  - 规则解释器
  - 内存隔离沙箱
  - 分块处理控制器
- 输出服务：
  - 动态CSV生成器
  - 时效性下载链接生成
  - 自动清理调度

**3. 关键处理流程**
用户->>前端: 提交URL
前端->>分析引擎: 页面请求
分析引擎->>前端: 元素分类报告
用户->>前端: 配置规则
前端->>爬取引擎: 规则集+URL
爬取引擎->>内存沙箱: 初始化会话
loop 分块处理
    内存沙箱->>目标网站: 请求分块
    目标网站-->>内存沙箱: HTML响应
    内存沙箱->>规则解释器: 应用规则
    规则解释器->>结果聚合: 有效数据
end
结果聚合->>CSV生成器: 转换格式
CSV生成器->>文件服务: 临时存储
文件服务->>前端: 下载链接

#### 技术实现要点
**内存管理**
- 沙箱隔离：每个会话独立内存空间
- 分块机制：每页处理不超过1000元素
- 熔断策略：内存超阈值自动降级

**规则引擎**
- 三层结构：
  - 元素选择层（CSS/XPath）
  - 过滤条件层（包含/排除规则）
  - 格式转换层（数据类型处理）
- 验证机制：实时规则测试接口

**爬取优化**
- 并发控制：goroutine池管理
- 动态UA：自动轮换User-Agent
- 超时处理：分级超时机制（连接/读取）

**安全防护**
- 输入消毒：URL/规则校验
- 敏感过滤：自动屏蔽隐私数据
- 访问限制：IP请求频率控制

#### 输出规范
**CSV生成**
- 动态列映射（基于用户规则）
- 大文件分块写入
- 自动表头生成

**API响应**
// 分析阶段响应
{
  "status": "success",
  "elements": {
    "text": [".article", "#content"],
    "links": [".nav > a"],
    "images": [".gallery img"]
  }
}

// 爬取结果响应
{
  "status": "completed",
  "download_url": "/download/output_12345.csv",
  "stats": {
    "total_items": 247,
    "time_elapsed": "3.2s"
  }
}

#### 部署约束
1. 零存储原则：
   - 会话结束自动释放内存
   - 临时文件15分钟有效期
   - 禁止数据库依赖

2. 资源隔离：
   - 每个请求独立goroutine
   - 文件写入锁机制
   - CPU占用限制器
```

## 许可证

MIT