package analysis

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/PuerkitoBio/goquery"
)

// HeadlessAnalyzer 无头浏览器分析引擎
type HeadlessAnalyzer struct {
	ctx    context.Context
	cancel context.CancelFunc
}

// NewHeadlessAnalyzer 创建无头浏览器分析引擎
func NewHeadlessAnalyzer() *HeadlessAnalyzer {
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

	return &HeadlessAnalyzer{
		ctx:    ctx,
		cancel: cancel,
	}
}

// AnalyzePageWithHeadless 使用无头浏览器分析页面
func (ha *HeadlessAnalyzer) AnalyzePageWithHeadless(targetURL string) (*PageAnalysis, error) {
	defer ha.cancel()

	// 使用无头浏览器获取页面
	html, err := ha.fetchPageWithHeadless(targetURL)
	if err != nil {
		return nil, err
	}

	// 解析HTML
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("解析HTML失败: %w", err)
	}

	// 分析页面结构
	return ha.analyzeDocument(doc), nil
}

// fetchPageWithHeadless 使用无头浏览器获取页面
func (ha *HeadlessAnalyzer) fetchPageWithHeadless(targetURL string) (string, error) {
	var html string
	
	// 设置超时
	ctx, cancel := context.WithTimeout(ha.ctx, 60*time.Second)
	defer cancel()

	// 执行Chrome任务
	err := chromedp.Run(ctx,
		// 导航到目标URL
		chromedp.Navigate(targetURL),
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

// analyzeDocument 分析文档结构
func (ha *HeadlessAnalyzer) analyzeDocument(doc *goquery.Document) *PageAnalysis {
	analysis := &PageAnalysis{
		Text:     make([]ElementInfo, 0),
		Links:    make([]ElementInfo, 0),
		Images:   make([]ElementInfo, 0),
		Tables:   make([]ElementInfo, 0),
		Lists:    make([]ElementInfo, 0),
		Headings: make([]ElementInfo, 0),
	}

	// 提取文本内容
	doc.Find("p, span, div").Each(func(i int, s *goquery.Selection) {
		text := strings.TrimSpace(s.Text())
		if text != "" && len(text) > 10 {
			analysis.Text = append(analysis.Text, ElementInfo{
				Selector:    "p, span, div",
				Count:       1,
				Description: "文本内容",
				Example:     truncateText(text, 50),
			})
		}
	})

	// 提取链接
	doc.Find("a").Each(func(i int, s *goquery.Selection) {
		if href, exists := s.Attr("href"); exists {
			analysis.Links = append(analysis.Links, ElementInfo{
				Selector:    "a[href]",
				Count:       1,
				Description: "链接",
				Example:     href,
			})
		}
	})

	// 提取图片
	doc.Find("img").Each(func(i int, s *goquery.Selection) {
		if src, exists := s.Attr("src"); exists {
			analysis.Images = append(analysis.Images, ElementInfo{
				Selector:    "img[src]",
				Count:       1,
				Description: "图片",
				Example:     src,
			})
		}
	})

	// 提取表格
	doc.Find("table").Each(func(i int, s *goquery.Selection) {
		html, _ := s.Html()
		if html != "" {
			analysis.Tables = append(analysis.Tables, ElementInfo{
				Selector:    "table",
				Count:       1,
				Description: "表格",
				Example:     truncateText(html, 100),
			})
		}
	})

	// 提取列表
	doc.Find("ul, ol").Each(func(i int, s *goquery.Selection) {
		html, _ := s.Html()
		if html != "" {
			analysis.Lists = append(analysis.Lists, ElementInfo{
				Selector:    "ul, ol",
				Count:       1,
				Description: "列表",
				Example:     truncateText(html, 100),
			})
		}
	})

	// 提取标题
	doc.Find("h1, h2, h3, h4, h5, h6").Each(func(i int, s *goquery.Selection) {
		text := strings.TrimSpace(s.Text())
		if text != "" {
			analysis.Headings = append(analysis.Headings, ElementInfo{
				Selector:    "h1, h2, h3, h4, h5, h6",
				Count:       1,
				Description: "标题",
				Example:     text,
			})
		}
	})

	return analysis
}



// Close 关闭无头浏览器
func (ha *HeadlessAnalyzer) Close() {
	if ha.cancel != nil {
		ha.cancel()
	}
}
