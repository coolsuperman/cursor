package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"zero-storage-crawler/internal/analysis"
	"zero-storage-crawler/internal/crawler"
	"zero-storage-crawler/internal/fileservice"
)

// RegisterRoutes 注册所有API路由
func RegisterRoutes(router *gin.Engine, baseURL string) {
	// 注册登录相关路由
	registerLoginRoutes(router, baseURL)
	
	// 首页路由
	router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title": "零存储爬虫服务",
		})
	})

	// API组
	api := router.Group("/api")
	{
		// 分析URL
		api.POST("/analyze", analyzeURL)
		
		// 执行爬取
		api.POST("/crawl", executeCrawl)
		
		// 获取爬取状态
		api.GET("/status/:id", getCrawlStatus)
		
		// 下载结果
		api.GET("/download/:id", downloadResult)
	}
}

// analyzeURL 分析URL并返回页面结构
func analyzeURL(c *gin.Context) {
	var request struct {
		URL string `json:"url" binding:"required,url"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		fmt.Printf("分析URL请求参数解析失败: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"message": "无效的URL",
		})
		return
	}

	fmt.Printf("开始分析URL: %s\n", request.URL)

	// 检查URL是否为特殊网站
	if strings.Contains(request.URL, "qimai.cn") {
		fmt.Println("检测到七麦数据网站，可能需要登录才能访问")
	}

	// 调用分析引擎
	elements, err := analysis.AnalyzePage(request.URL)
	if err != nil {
		fmt.Printf("分析失败: %v\n", err)
		
		// 检查是否是特定错误类型
		if strings.Contains(err.Error(), "验证码") || strings.Contains(err.Error(), "需要登录") {
			c.JSON(http.StatusForbidden, gin.H{
				"status": "error",
				"message": err.Error(),
				"require_login": true,
			})
			return
		}
		
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"message": "分析失败: " + err.Error(),
		})
		return
	}

	fmt.Printf("分析成功，找到%d种元素类型\n", 
		len(elements.Text) + len(elements.Links) + len(elements.Images) + 
		len(elements.Tables) + len(elements.Lists) + len(elements.Headings))

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"elements": elements,
	})
}

// executeCrawl 执行爬取任务
func executeCrawl(c *gin.Context) {
	var request struct {
		URL       string                 `json:"url" binding:"required,url"`
		Rules     map[string]interface{} `json:"rules" binding:"required"`
		Config    map[string]interface{} `json:"config"`
		SessionID string                 `json:"session_id"` // 可选的会话ID，用于认证爬取
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"message": "无效的请求参数",
		})
		return
	}

	// 创建爬取任务
	taskID, err := crawler.CreateTask(request.URL, request.Rules, request.Config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"message": "创建任务失败: " + err.Error(),
		})
		return
	}

	// 如果提供了会话ID，则设置到任务中
	if request.SessionID != "" {
		crawler.SetTaskSessionID(taskID, request.SessionID)
	}

	// 启动爬取任务（异步）
	go crawler.ExecuteTask(taskID)

	c.JSON(http.StatusAccepted, gin.H{
		"status": "accepted",
		"task_id": taskID,
		"message": "爬取任务已启动",
	})
}

// getCrawlStatus 获取爬取任务状态
func getCrawlStatus(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"message": "任务ID不能为空",
		})
		return
	}

	// 获取任务状态
	status, err := crawler.GetTaskStatus(taskID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status": "error",
			"message": "任务不存在或已过期",
		})
		return
	}

	c.JSON(http.StatusOK, status)
}

// downloadResult 下载爬取结果
func downloadResult(c *gin.Context) {
	fileID := c.Param("id")
	if fileID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"message": "文件ID不能为空",
		})
		return
	}

	// 获取文件信息
	filePath, fileName, err := fileservice.GetFile(fileID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status": "error",
			"message": "文件不存在或已过期",
		})
		return
	}

	// 设置下载头
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Disposition", "attachment; filename="+fileName)
	c.Header("Content-Type", "text/csv")
	c.File(filePath)
}