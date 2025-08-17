package crawler

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/PuerkitoBio/goquery"
)

// HeadlessCrawler 无头浏览器爬虫
type HeadlessCrawler struct {
	*Crawler
	ctx    context.Context
	cancel context.CancelFunc
}

// NewHeadlessCrawler 创建无头浏览器爬虫
func NewHeadlessCrawler(url string, rules map[string]interface{}, config map[string]interface{}, sessionID string) (*HeadlessCrawler, error) {
	baseCrawler, err := NewCrawler(url, rules, config, sessionID)
	if err != nil {
		return nil, err
	}

	// 创建Chrome选项
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("disable-web-security", true),
		chromedp.Flag("disable-features", "VizDisplayCompositor"),
		chromedp.Flag("disable-extensions", true),
		chromedp.Flag("disable-plugins", true),
		chromedp.Flag("disable-images", false),
		chromedp.Flag("disable-javascript", false),
		chromedp.Flag("user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36"),
	)

	// 创建Chrome实例
	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	ctx, _ := chromedp.NewContext(allocCtx)

	return &HeadlessCrawler{
		Crawler: baseCrawler,
		ctx:     ctx,
		cancel:  cancel,
	}, nil
}

// Execute 执行无头浏览器爬取
func (hc *HeadlessCrawler) Execute(progressCallback func(float64)) ([]map[string]string, error) {
	defer hc.cancel()

	// 解析规则
	selectors, err := hc.parseRules()
	if err != nil {
		return nil, err
	}

	// 使用无头浏览器获取页面
	html, err := hc.fetchPageWithHeadless()
	if err != nil {
		return nil, err
	}

	// 解析HTML
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("解析HTML失败: %w", err)
	}

	// 计算总元素数量
	totalElements := 0
	for _, selector := range selectors {
		totalElements += doc.Find(selector).Length()
	}

	if totalElements == 0 {
		return nil, fmt.Errorf("未找到匹配的元素")
	}

	// 处理元素
	processedElements := 0
	for name, selector := range selectors {
		elements := doc.Find(selector)
		
		// 更新进度
		if progressCallback != nil {
			progress := float64(processedElements) / float64(totalElements) * 100
			progressCallback(progress)
		}

		// 处理每个元素
		elements.Each(func(i int, s *goquery.Selection) {
			// 提取数据
			data := hc.extractData(name, s)
			
			// 添加到结果
			hc.resultsMutex.Lock()
			hc.Results = append(hc.Results, data)
			hc.resultsMutex.Unlock()
			
			// 更新进度
			processedElements++
			if progressCallback != nil && i%10 == 0 {
				progress := float64(processedElements) / float64(totalElements) * 100
				progressCallback(progress)
			}
		})
	}

	// 完成进度
	if progressCallback != nil {
		progressCallback(100)
	}

	return hc.Results, nil
}

// parseRules 解析爬取规则
func (hc *HeadlessCrawler) parseRules() (map[string]string, error) {
	selectors := make(map[string]string)

	for key, value := range hc.Rules {
		if selector, ok := value.(string); ok {
			selectors[key] = selector
		} else if ruleMap, ok := value.(map[string]interface{}); ok {
			if selector, ok := ruleMap["selector"].(string); ok {
				selectors[key] = selector
			}
		}
	}

	if len(selectors) == 0 {
		return nil, fmt.Errorf("未找到有效的选择器规则")
	}

	return selectors, nil
}

// extractData 从元素中提取数据
func (hc *HeadlessCrawler) extractData(name string, s *goquery.Selection) map[string]string {
	data := make(map[string]string)

	// 获取规则详情
	var extractType string
	var attr string

	if ruleMap, ok := hc.Rules[name].(map[string]interface{}); ok {
		if t, ok := ruleMap["type"].(string); ok {
			extractType = t
		}
		if a, ok := ruleMap["attr"].(string); ok {
			attr = a
		}
	}

	// 根据类型提取数据
	switch extractType {
	case "text":
		data[name] = s.Text()
	case "html":
		html, _ := s.Html()
		data[name] = html
	case "attr":
		if attr != "" {
			val, exists := s.Attr(attr)
			if exists {
				data[name] = val
			}
		}
	default:
		// 默认提取文本
		data[name] = s.Text()
	}

	return data
}

// GetMemoryUsage 获取内存使用情况
func (hc *HeadlessCrawler) GetMemoryUsage() float64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return float64(m.Alloc) / 1024 / 1024 // 转换为MB
}

// fetchPageWithHeadless 使用无头浏览器获取页面
func (hc *HeadlessCrawler) fetchPageWithHeadless() (string, error) {
	var html string
	
	// 设置超时
	ctx, cancel := context.WithTimeout(hc.ctx, 60*time.Second)
	defer cancel()

	// 执行Chrome任务
	err := chromedp.Run(ctx,
		// 导航到目标URL
		chromedp.Navigate(hc.URL),
		// 等待页面加载完成
		chromedp.WaitReady("body", chromedp.ByQuery),
		// 等待一段时间确保页面完全加载
		chromedp.Sleep(2*time.Second),
		// 获取页面HTML
		chromedp.OuterHTML("html", &html),
	)

	if err != nil {
		return "", fmt.Errorf("无头浏览器执行失败: %w", err)
	}

	return html, nil
}

// Close 关闭无头浏览器
func (hc *HeadlessCrawler) Close() {
	if hc.cancel != nil {
		hc.cancel()
	}
}
