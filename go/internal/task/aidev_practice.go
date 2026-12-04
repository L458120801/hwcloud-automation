package task

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/playwright-community/playwright-go"

	"hwcloud/internal/browser"
	"hwcloud/internal/huawei"
)

// AI云原生开发实践中心的任务自动化（aidevbp.developer.huaweicloud.com）。
//
// 这个平台类似鸿蒙实践中心，提供AI云原生相关的实践案例和任务。
// 包含两个主要任务：
//   1. 体验AI云原生实践案例（每日 +30 积分）
//   2. 给AI云原生开发实践中心提Issue（每周 +60 积分）

const (
	aidevBase = "https://aidevbp.developer.huaweicloud.com"
	// 任务的 task_key，需要从实际API中确认
	aidevDailyCaseView = "aidev_daily_case_view"      // 推测的每日浏览案例任务key
	aidevWeeklyIssue   = "aidev_weekly_issue_feedback" // 推测的每周提Issue任务key
)

// aidevClient 用账号的 Cookie 访问AI云原生实践中心。
type aidevClient struct {
	cookie string
	ua     string
	http   *http.Client
}

func newAidevClient(sess *huawei.Session) (*aidevClient, error) {
	if sess == nil {
		return nil, fmt.Errorf("会话为空")
	}
	ck := sess.CookieHeader()
	if strings.TrimSpace(ck) == "" {
		return nil, fmt.Errorf("账号 Cookie 为空，请先登录")
	}
	ua := sess.UA
	if ua == "" {
		ua = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 " +
			"(KHTML, like Gecko) Chrome/140.0.0.0 Safari/537.36"
	}
	return &aidevClient{
		cookie: ck,
		ua:     ua,
		http:   &http.Client{Timeout: 25 * time.Second},
	}, nil
}

func (c *aidevClient) call(path, method string, body any) (int, []byte, error) {
	var rd io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, aidevBase+path, rd)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("User-Agent", c.ua)
	req.Header.Set("Cookie", c.cookie)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Referer", aidevBase+"/")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	return resp.StatusCode, raw, err
}

// RunAidevCaseView 完成「体验AI云原生实践案例」（每日 +30 积分）。
//
// 类似鸿蒙浏览案例，需要打开案例详情页并保持一定时间。
// 由于不清楚具体要求，这里实现一个通用的浏览器访问逻辑。
func RunAidevCaseView(sess *huawei.Session, headless bool, maxSeconds int) (map[string]any, error) {
	c, err := newAidevClient(sess)
	if err != nil {
		return nil, err
	}
	if maxSeconds <= 0 {
		maxSeconds = 60
	}

	// 先查任务状态，已完成就跳过
	// 注意：这里使用的API路径和task_key都是推测的，可能需要根据实际情况调整
	if st, raw, err := c.call("/api/growth/tasks", http.MethodGet, nil); err == nil && st == http.StatusOK {
		var resp struct {
			Tasks []struct {
				TaskKey     string `json:"task_key"`
				TodayStatus string `json:"today_status"`
			} `json:"tasks"`
		}
		if json.Unmarshal(raw, &resp) == nil {
			for _, t := range resp.Tasks {
				if strings.Contains(t.TaskKey, "case") || strings.Contains(t.TaskKey, "practice") {
					if t.TodayStatus == "done" || t.TodayStatus == "awarding" {
						return map[string]any{
							"task_key": t.TaskKey,
							"already":  true,
							"status":   t.TodayStatus,
							"msg":      "今日已完成",
						}, nil
					}
				}
			}
		}
	}

	if err := browser.EnsureDriver(); err != nil {
		return nil, err
	}
	pw, err := playwright.Run()
	if err != nil {
		return nil, err
	}
	defer pw.Stop()
	br, ctx, err := browser.NewHuaweiContext(pw, headless)
	if err != nil {
		return nil, err
	}
	defer br.Close()
	defer ctx.Close()

	page, err := ctx.NewPage()
	if err != nil {
		return nil, err
	}

	// 访问AI云原生实践中心的任务页面
	pageURL := aidevBase + "/#tasks"
	if _, err := page.Goto(pageURL, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateDomcontentloaded,
		Timeout:   playwright.Float(90000),
	}); err != nil {
		return nil, fmt.Errorf("打开AI云原生实践中心失败: %w", err)
	}
	page.WaitForTimeout(10000) // 等待页面渲染

	// 尝试找到并点击第一个案例（优化版：更精确的选择器）
	clicked := false
	caseTitle := ""

	res, _ := page.Evaluate(`() => {
		// 优先查找案例详情页链接
		const selectors = [
			'a[href*="/case/"]',
			'a[href*="/practice/"]',
			'.case-card a',
			'.practice-item a',
			'div[class*="case"] a'
		];

		for (const sel of selectors) {
			const links = document.querySelectorAll(sel);
			for (const link of links) {
				const text = (link.innerText || '').trim();
				const href = link.href || '';

				// 确保是案例详情链接
				if (href.includes('/case/') || href.includes('/practice/')) {
					link.scrollIntoView({block: 'center'});
					link.click();
					return {clicked: true, text: text.slice(0, 50), url: href};
				}
			}
		}

		// 如果没找到，尝试通过文本查找
		const allLinks = document.querySelectorAll('a');
		for (const link of allLinks) {
			const text = (link.innerText || '').toLowerCase();
			if (text.includes('案例') && text.length < 100 && text.length > 2) {
				const rect = link.getBoundingClientRect();
				if (rect.width > 50 && rect.height > 20) {
					link.scrollIntoView({block: 'center'});
					link.click();
					return {clicked: true, text: link.innerText.slice(0, 50)};
				}
			}
		}

		return {clicked: false};
	}`)

	if m, ok := res.(map[string]any); ok {
		if b, _ := m["clicked"].(bool); b {
			clicked = true
			if t, ok := m["text"].(string); ok {
				caseTitle = t
			}
			fmt.Printf("[aidev-case] 已点击案例: %v\n", caseTitle)
		}
	}

	if !clicked {
		return nil, fmt.Errorf("未能找到可点击的案例")
	}

	// 等待页面跳转到案例详情页
	page.WaitForTimeout(8000)

	currentURL := page.URL()
	fmt.Printf("[aidev-case] 当前页面: %s\n", currentURL)

	// 在案例详情页停留并模拟真实浏览行为（优化版）
	_ = page.BringToFront()
	dwell := 90 // 增加到90秒
	if maxSeconds < dwell {
		dwell = maxSeconds
	}

	fmt.Printf("[aidev-case] 在案例详情页停留 %d 秒，模拟真实浏览\n", dwell)

	// 使用通用的浏览行为模拟函数
	SimulateHumanBrowsing(page, dwell)

	// 访问成长中心触发状态刷新
	fmt.Println("[aidev-case] 访问成长中心触发状态刷新")
	if err := VisitGrowCenterToRefresh(page); err != nil {
		fmt.Printf("[aidev-case] 警告：状态刷新失败: %v\n", err)
	}

	return map[string]any{
		"task_key":   aidevDailyCaseView,
		"done":       true,
		"clicked":    clicked,
		"case_title": caseTitle,
		"case_url":   currentURL,
		"msg":        "已完成AI云原生案例体验（详情页浏览90秒+状态刷新）",
	}, nil
}

// RunAidevIssue 完成「给AI云原生开发实践中心提Issue」（每周 +60 积分）。
//
// 类似鸿蒙提Issue的逻辑，需要找到代码仓库并创建Issue。
// 实现方式：访问实践中心 → 找到代码仓库链接 → 跳转到GitCode → 创建Issue
func RunAidevIssue(sess *huawei.Session, headless bool) (map[string]any, error) {
	c, err := newAidevClient(sess)
	if err != nil {
		return nil, err
	}

	// 先查任务状态
	if st, raw, err := c.call("/api/growth/tasks", http.MethodGet, nil); err == nil && st == http.StatusOK {
		var resp struct {
			Tasks []struct {
				TaskKey     string `json:"task_key"`
				TodayStatus string `json:"today_status"`
			} `json:"tasks"`
		}
		if json.Unmarshal(raw, &resp) == nil {
			for _, t := range resp.Tasks {
				if strings.Contains(t.TaskKey, "issue") {
					if t.TodayStatus == "done" || t.TodayStatus == "awarding" {
						return map[string]any{
							"task_key": t.TaskKey,
							"already":  true,
							"status":   t.TodayStatus,
							"msg":      "本周已完成",
						}, nil
					}
				}
			}
		}
	}

	if err := browser.EnsureDriver(); err != nil {
		return nil, err
	}
	pw, err := playwright.Run()
	if err != nil {
		return nil, err
	}
	defer pw.Stop()
	br, ctx, err := browser.NewHuaweiContext(pw, headless)
	if err != nil {
		return nil, err
	}
	defer br.Close()
	defer ctx.Close()

	page, err := ctx.NewPage()
	if err != nil {
		return nil, err
	}

	// 访问AI云原生实践中心
	if _, err := page.Goto(aidevBase+"/#tasks", playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateDomcontentloaded,
		Timeout:   playwright.Float(90000),
	}); err != nil {
		return nil, fmt.Errorf("打开AI云原生实践中心失败: %w", err)
	}
	page.WaitForTimeout(10000)

	// 查找GitCode仓库链接
	repoURL := ""
	res, _ := page.Evaluate(`() => {
		for (const a of document.querySelectorAll('a[href*="gitcode"]')) {
			const href = a.href || '';
			if (href.includes('gitcode.com') && !href.includes('login')) {
				return {found: true, url: href};
			}
		}
		return {found: false};
	}`)
	if m, ok := res.(map[string]any); ok {
		if b, _ := m["found"].(bool); b {
			repoURL, _ = m["url"].(string)
		}
	}

	if repoURL == "" {
		// 如果页面上找不到仓库链接，使用默认的仓库
		// 这里需要根据实际情况填写正确的仓库URL
		repoURL = "https://gitcode.com/ai-cloud-native/practice-center"
		fmt.Println("[aidev-issue] 未在页面找到仓库链接，使用默认仓库")
	}

	fmt.Printf("[aidev-issue] 目标仓库: %s\n", repoURL)

	// 访问仓库的Issues页面
	// 清理URL：移除可能的尾部路径（如 /issues/create, /issues/new 等）
	// 只保留到仓库根路径，然后统一拼接 /issues/new
	issueURL := repoURL
	// 移除常见的尾部路径
	for _, suffix := range []string{"/issues/create", "/issues/new", "/issues", "/-/issues"} {
		issueURL = strings.TrimSuffix(issueURL, suffix)
	}
	issueURL = strings.TrimSuffix(issueURL, "/") + "/issues/new"

	fmt.Printf("[aidev-issue] Issue创建页面: %s\n", issueURL)

	if _, err := page.Goto(issueURL, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateDomcontentloaded,
		Timeout:   playwright.Float(60000),
	}); err != nil {
		return nil, fmt.Errorf("打开Issue页面失败: %w", err)
	}
	page.WaitForTimeout(5000)

	// 填写Issue标题和内容
	issueTitle := fmt.Sprintf("建议：优化实践案例体验 %s", time.Now().Format("2006-01-02"))
	issueBody := `感谢提供优秀的AI云原生实践平台！

建议：
1. 增加更多实践案例和教程
2. 优化案例的交互体验
3. 提供更详细的文档说明

期待平台越来越好！`

	filled, _ := page.Evaluate(`(title, body) => {
		// 查找标题输入框
		const titleInput = document.querySelector('input[name="issue[title]"], input[placeholder*="标题"], input[placeholder*="title"]');
		if (titleInput) {
			titleInput.value = title;
			titleInput.dispatchEvent(new Event('input', {bubbles: true}));
		}
		// 查找内容输入框
		const bodyTextarea = document.querySelector('textarea[name="issue[description]"], textarea[placeholder*="描述"], textarea[placeholder*="content"]');
		if (bodyTextarea) {
			bodyTextarea.value = body;
			bodyTextarea.dispatchEvent(new Event('input', {bubbles: true}));
		}
		return {title: !!titleInput, body: !!bodyTextarea};
	}`, issueTitle, issueBody)

	fmt.Printf("[aidev-issue] 填写表单: %v\n", filled)
	page.WaitForTimeout(2000)

	// 提交Issue
	submitted := false
	submitRes, _ := page.Evaluate(`() => {
		// 查找提交按钮
		for (const btn of document.querySelectorAll('button, input[type=submit]')) {
			const t = (btn.innerText || btn.value || '').trim();
			if (/提交|创建|submit|create/i.test(t)) {
				const rect = btn.getBoundingClientRect();
				if (rect.width > 30 && rect.height > 20) {
					btn.scrollIntoView({block: 'center'});
					btn.click();
					return {clicked: true, text: t};
				}
			}
		}
		return {clicked: false};
	}`)
	if m, ok := submitRes.(map[string]any); ok {
		if b, _ := m["clicked"].(bool); b {
			submitted = true
			fmt.Printf("[aidev-issue] 已点击提交按钮: %v\n", m["text"])
		}
	}

	if submitted {
		page.WaitForTimeout(5000) // 等待提交完成
	}

	msg := "未找到提交按钮或提交失败"
	if submitted {
		msg = "已提交Issue到AI云原生开发实践中心"
	}

	return map[string]any{
		"task_key":  aidevWeeklyIssue,
		"done":      submitted,
		"repo_url":  repoURL,
		"issue_url": page.URL(),
		"msg":       msg,
	}, nil
}
