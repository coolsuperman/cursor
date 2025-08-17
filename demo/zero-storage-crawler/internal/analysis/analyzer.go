package analysis

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// ElementType 元素类型
type ElementType string

const (
	TextType    ElementType = "text"
	LinkType    ElementType = "links"
	ImageType   ElementType = "images"
	TableType   ElementType = "tables"
	ListType    ElementType = "lists"
	HeadingType ElementType = "headings"
)

// ElementInfo 元素信息
type ElementInfo struct {
	Selector    string `json:"selector"`
	Count       int    `json:"count"`
	Description string `json:"description"`
	Example     string `json:"example,omitempty"`
}

// PageAnalysis 页面分析结果
type PageAnalysis struct {
	Text     []ElementInfo `json:"text,omitempty"`
	Links    []ElementInfo `json:"links,omitempty"`
	Images   []ElementInfo `json:"images,omitempty"`
	Tables   []ElementInfo `json:"tables,omitempty"`
	Lists    []ElementInfo `json:"lists,omitempty"`
	Headings []ElementInfo `json:"headings,omitempty"`
}

// AnalyzePage 分析页面结构
func AnalyzePage(targetURL string) (*PageAnalysis, error) {
	// 解析URL
	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		return nil, fmt.Errorf("URL解析失败: %w", err)
	}
	
	// 检查是否是特殊网站
	isQimaiSite := strings.Contains(parsedURL.Host, "qimai.cn")
	isDiandianSite := strings.Contains(parsedURL.Host, "diandian.com")
	
	// 对于特殊网站，使用无头浏览器
	if isQimaiSite || isDiandianSite {
		fmt.Println("检测到特殊网站，使用无头浏览器进行分析...")
		headlessAnalyzer := NewHeadlessAnalyzer()
		defer headlessAnalyzer.Close()
		return headlessAnalyzer.AnalyzePageWithHeadless(targetURL)
	}
	
	// 创建HTTP客户端
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// 发送请求
	req, err := http.NewRequest("GET", targetURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置User-Agent，为特殊网站使用更真实的浏览器UA
	userAgent := "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36"
	if isQimaiSite || isDiandianSite {
		userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36"
	}
	req.Header.Set("User-Agent", userAgent)
	
	// 为特殊网站添加额外的请求头
	if isQimaiSite {
		fmt.Println("分析引擎检测到七麦数据网站，应用特殊处理...")
		// 添加常见浏览器请求头
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7")
		req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
		req.Header.Set("Accept-Encoding", "gzip, deflate, br, zstd")
		req.Header.Set("Cache-Control", "no-cache")
		req.Header.Set("Pragma", "no-cache")
		req.Header.Set("Sec-Ch-Ua", "\"Chromium\";v=\"134\", \"Not:A-Brand\";v=\"24\", \"Google Chrome\";v=\"134\"")
		req.Header.Set("Sec-Ch-Ua-Mobile", "?0")
		req.Header.Set("Sec-Ch-Ua-Platform", "\"macOS\"")
		req.Header.Set("Sec-Fetch-Dest", "iframe")
		req.Header.Set("Sec-Fetch-Mode", "navigate")
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		req.Header.Set("Sec-Fetch-Storage-Access", "active")
		req.Header.Set("Upgrade-Insecure-Requests", "1")
		req.Header.Set("Connection", "keep-alive")
		req.Header.Set("Host", "www.qimai.cn")
		
		// 添加Referer
		req.Header.Set("Referer", "http://localhost:8080/")
		
		// 添加synct Cookie
		timestamp := time.Now().Unix()
		syncCookieValue := fmt.Sprintf("%d.534", timestamp)
		cookie := &http.Cookie{
			Name:   "synct",
			Value:  syncCookieValue,
			Domain: ".qimai.cn",
			Path:   "/",
			MaxAge: 259200, // 3天
		}
		req.AddCookie(cookie)
		
		// 添加随机延迟，避免被检测为爬虫
		delay := 2000 + rand.Intn(3000) // 2-5秒随机延迟
		fmt.Printf("为七麦网站请求添加%d毫秒延迟...\n", delay)
		time.Sleep(time.Duration(delay) * time.Millisecond)
	}

	// 执行请求
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 检查状态码
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("请求返回非200状态码: %d", resp.StatusCode)
	}

	// 读取响应体
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应体失败: %w", err)
	}
	
	// 检查是否包含反爬虫检测
	bodyStr := string(bodyBytes)
	if isQimaiSite && (strings.Contains(bodyStr, "验证码") || strings.Contains(bodyStr, "captcha") || strings.Contains(bodyStr, "请进行验证")) {
		return nil, fmt.Errorf("七麦数据网站要求验证码，需要人工干预")
	}

	// 解析HTML
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("解析HTML失败: %w", err)
	}

	// 分析页面结构
	analysis := &PageAnalysis{
		Text:     analyzeTextElements(doc),
		Links:    analyzeLinkElements(doc),
		Images:   analyzeImageElements(doc),
		Tables:   analyzeTableElements(doc),
		Lists:    analyzeListElements(doc),
		Headings: analyzeHeadingElements(doc),
	}

	// 检查是否找到任何元素
	if len(analysis.Text) == 0 && len(analysis.Links) == 0 && 
	   len(analysis.Images) == 0 && len(analysis.Tables) == 0 && 
	   len(analysis.Lists) == 0 && len(analysis.Headings) == 0 {
		return nil, errors.New("未找到可分析的元素")
	}

	return analysis, nil
}

// analyzeTextElements 分析文本元素
func analyzeTextElements(doc *goquery.Document) []ElementInfo {
	var elements []ElementInfo

	// 分析段落
	paragraphs := doc.Find("p")
	if paragraphs.Length() > 0 {
		example := ""
		paragraphs.First().Each(func(i int, s *goquery.Selection) {
			example = truncateText(s.Text(), 50)
		})

		elements = append(elements, ElementInfo{
			Selector:    "p",
			Count:       paragraphs.Length(),
			Description: "段落文本",
			Example:     example,
		})
	}

	// 分析文章内容
	articles := doc.Find("article")
	if articles.Length() > 0 {
		elements = append(elements, ElementInfo{
			Selector:    "article",
			Count:       articles.Length(),
			Description: "文章内容",
		})
	}

	// 分析主要内容区域
	mainContent := doc.Find("main, .content, #content, .main-content")
	if mainContent.Length() > 0 {
		elements = append(elements, ElementInfo{
			Selector:    getUniqueSelector(mainContent),
			Count:       mainContent.Length(),
			Description: "主要内容区域",
		})
	}

	// 分析div内文本
	textDivs := doc.Find("div").FilterFunction(func(i int, s *goquery.Selection) bool {
		text := strings.TrimSpace(s.Text())
		childrenText := strings.TrimSpace(s.Children().Text())
		// 如果div有直接文本内容（非全部来自子元素）
		return len(text) > 100 && len(text)-len(childrenText) > 20
	})

	if textDivs.Length() > 0 {
		// 尝试找到有class或id的div
		textDivs.Each(func(i int, s *goquery.Selection) {
			if i >= 5 { // 限制最多添加5个文本div
				return
			}
			
			selector := getElementSelector(s)
			if selector != "div" { // 只添加有唯一标识的div
				example := truncateText(s.Text(), 50)
				elements = append(elements, ElementInfo{
					Selector:    selector,
					Count:       1,
					Description: "文本区块",
					Example:     example,
				})
			}
		})
	}

	return elements
}

// analyzeLinkElements 分析链接元素
func analyzeLinkElements(doc *goquery.Document) []ElementInfo {
	var elements []ElementInfo

	// 所有链接
	allLinks := doc.Find("a[href]")
	if allLinks.Length() > 0 {
		elements = append(elements, ElementInfo{
			Selector:    "a[href]",
			Count:       allLinks.Length(),
			Description: "所有链接",
		})
	}

	// 导航链接
	navLinks := doc.Find("nav a, .nav a, .navigation a, .menu a")
	if navLinks.Length() > 0 {
		elements = append(elements, ElementInfo{
			Selector:    "nav a, .nav a, .navigation a, .menu a",
			Count:       navLinks.Length(),
			Description: "导航链接",
		})
	}

	// 分页链接
	paginationLinks := doc.Find(".pagination a, .pager a, nav.pages a")
	if paginationLinks.Length() > 0 {
		elements = append(elements, ElementInfo{
			Selector:    ".pagination a, .pager a, nav.pages a",
			Count:       paginationLinks.Length(),
			Description: "分页链接",
		})
	}

	return elements
}

// analyzeImageElements 分析图片元素
func analyzeImageElements(doc *goquery.Document) []ElementInfo {
	var elements []ElementInfo

	// 所有图片
	allImages := doc.Find("img[src]")
	if allImages.Length() > 0 {
		elements = append(elements, ElementInfo{
			Selector:    "img[src]",
			Count:       allImages.Length(),
			Description: "所有图片",
		})
	}

	// 图库图片
	galleryImages := doc.Find(".gallery img, .carousel img, .slider img")
	if galleryImages.Length() > 0 {
		elements = append(elements, ElementInfo{
			Selector:    ".gallery img, .carousel img, .slider img",
			Count:       galleryImages.Length(),
			Description: "图库/轮播图片",
		})
	}

	// 产品图片
	productImages := doc.Find(".product img, .item img, .thumbnail img")
	if productImages.Length() > 0 {
		elements = append(elements, ElementInfo{
			Selector:    ".product img, .item img, .thumbnail img",
			Count:       productImages.Length(),
			Description: "产品/项目图片",
		})
	}

	return elements
}

// analyzeTableElements 分析表格元素
func analyzeTableElements(doc *goquery.Document) []ElementInfo {
	var elements []ElementInfo

	// 所有表格
	allTables := doc.Find("table")
	if allTables.Length() > 0 {
		elements = append(elements, ElementInfo{
			Selector:    "table",
			Count:       allTables.Length(),
			Description: "所有表格",
		})
	}

	// 数据表格
	dataTables := doc.Find(".data-table, .table, table.data")
	if dataTables.Length() > 0 {
		elements = append(elements, ElementInfo{
			Selector:    ".data-table, .table, table.data",
			Count:       dataTables.Length(),
			Description: "数据表格",
		})
	}

	return elements
}

// analyzeListElements 分析列表元素
func analyzeListElements(doc *goquery.Document) []ElementInfo {
	var elements []ElementInfo

	// 无序列表
	ulLists := doc.Find("ul")
	if ulLists.Length() > 0 {
		elements = append(elements, ElementInfo{
			Selector:    "ul",
			Count:       ulLists.Length(),
			Description: "无序列表",
		})
	}

	// 有序列表
	olLists := doc.Find("ol")
	if olLists.Length() > 0 {
		elements = append(elements, ElementInfo{
			Selector:    "ol",
			Count:       olLists.Length(),
			Description: "有序列表",
		})
	}

	// 定义列表
	dlLists := doc.Find("dl")
	if dlLists.Length() > 0 {
		elements = append(elements, ElementInfo{
			Selector:    "dl",
			Count:       dlLists.Length(),
			Description: "定义列表",
		})
	}

	return elements
}

// analyzeHeadingElements 分析标题元素
func analyzeHeadingElements(doc *goquery.Document) []ElementInfo {
	var elements []ElementInfo

	// 所有标题
	headings := doc.Find("h1, h2, h3, h4, h5, h6")
	if headings.Length() > 0 {
		elements = append(elements, ElementInfo{
			Selector:    "h1, h2, h3, h4, h5, h6",
			Count:       headings.Length(),
			Description: "所有标题",
		})
	}

	// 主标题
	mainHeading := doc.Find("h1")
	if mainHeading.Length() > 0 {
		example := ""
		mainHeading.First().Each(func(i int, s *goquery.Selection) {
			example = truncateText(s.Text(), 50)
		})
		
		elements = append(elements, ElementInfo{
			Selector:    "h1",
			Count:       mainHeading.Length(),
			Description: "主标题",
			Example:     example,
		})
	}

	// 副标题
	subHeadings := doc.Find("h2")
	if subHeadings.Length() > 0 {
		elements = append(elements, ElementInfo{
			Selector:    "h2",
			Count:       subHeadings.Length(),
			Description: "副标题",
		})
	}

	return elements
}

// 获取元素的唯一选择器
func getElementSelector(s *goquery.Selection) string {
	// 尝试使用ID
	if id, exists := s.Attr("id"); exists && id != "" {
		return "#" + id
	}

	// 尝试使用class
	if class, exists := s.Attr("class"); exists && class != "" {
		classes := strings.Fields(class)
		if len(classes) > 0 {
			return "." + classes[0]
		}
	}

	// 回退到标签名
	return goquery.NodeName(s)
}

// 获取元素集合的唯一选择器
func getUniqueSelector(s *goquery.Selection) string {
	if s.Length() == 0 {
		return ""
	}

	// 尝试找到第一个元素的选择器
	first := s.First()
	return getElementSelector(first)
}

// 截断文本
func truncateText(text string, maxLen int) string {
	text = strings.TrimSpace(text)
	if len(text) <= maxLen {
		return text
	}
	return text[:maxLen-3] + "..."
}
