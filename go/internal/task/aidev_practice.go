package task

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/playwright-community/playwright-go"

	"hwcloud/internal/browser"
	"hwcloud/internal/config"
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
	// 每日体验任务固定使用经手工验证的案例。
	aidevDailyPracticeID  = "p_5ba0c857"
	aidevCaseReadyText    = "Browser-码道内置浏览器精准调整web页面"
	aidevStartRequestText = "正在请求打开本地码道"
	aidevStartSentText    = "码道启动请求已发送"
	aidevCaseLoadAttempts = 10
	aidevCaseLoadTimeout  = 2 * time.Minute
	aidevCaseDefaultDwell = 90
	aidevStartTextTimeout = 60 * time.Second

	// 任务的 task_key，需要从实际API中确认
	aidevDailyCaseView = "aidev_daily_case_view"       // 推测的每日浏览案例任务key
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

func aidevHasVisibleMatch(locator playwright.Locator) bool {
	count, err := locator.Count()
	if err != nil {
		return false
	}
	for i := 0; i < count; i++ {
		visible, err := locator.Nth(i).IsVisible()
		if err == nil && visible {
			return true
		}
	}
	return false
}

// waitForAidevCasePage 最多完整重试十次打开固定案例，次数包含首次尝试。
// 每次尝试最多等待两分钟完成导航及页面就绪；就绪后再稳定等待5秒。
// 若出现可见的网络错误“重试”按钮，不点击它，而是重新导航并从步骤4起点开始。
func waitForAidevCasePage(page playwright.Page, caseURL string) error {
	var lastErr error
	readyText := page.GetByText(aidevCaseReadyText, playwright.PageGetByTextOptions{})
	retryButton := page.Locator(`button:has-text("重试"), [role="button"]:has-text("重试"), a:has-text("重试")`)
	pollInterval := 500 * time.Millisecond

	for attempt := 1; attempt <= aidevCaseLoadAttempts; attempt++ {
		var attemptErr error
		deadline := time.Now().Add(aidevCaseLoadTimeout)
		fmt.Printf("[aidev-case] 打开案例页（第%d/%d次，单次超时%d秒）...\n",
			attempt, aidevCaseLoadAttempts, int(aidevCaseLoadTimeout.Seconds()))

		_, err := page.Goto(caseURL, playwright.PageGotoOptions{
			WaitUntil: playwright.WaitUntilStateDomcontentloaded,
			Timeout:   playwright.Float(float64(aidevCaseLoadTimeout.Milliseconds())),
		})
		if err != nil {
			if aidevHasVisibleMatch(retryButton) {
				attemptErr = fmt.Errorf("导航后出现可见的“重试”按钮；未点击，重新开始步骤4")
			} else {
				attemptErr = fmt.Errorf("导航到案例页失败: %w", err)
			}
			lastErr = attemptErr
			fmt.Printf("[aidev-case] 第%d/%d次失败: %v\n", attempt, aidevCaseLoadAttempts, attemptErr)
			continue
		}

		for time.Now().Before(deadline) {
			// 页面就绪优先：若两种标志同时存在，按成功加载处理。
			if aidevHasVisibleMatch(readyText) {
				fmt.Printf("[aidev-case] 页面就绪标志已匹配：%s\n", aidevCaseReadyText)
				page.WaitForTimeout(5000)
				return nil
			}
			if aidevHasVisibleMatch(retryButton) {
				attemptErr = fmt.Errorf("页面出现可见的“重试”按钮；未点击，重新开始步骤4")
				break
			}

			remaining := time.Until(deadline)
			waitFor := pollInterval
			if remaining < waitFor {
				waitFor = remaining
			}
			if waitFor > 0 {
				page.WaitForTimeout(float64(waitFor.Milliseconds()))
			}
		}

		if attemptErr == nil {
			attemptErr = fmt.Errorf("等待页面就绪标志超过单次%d秒超时", int(aidevCaseLoadTimeout.Seconds()))
		}
		lastErr = attemptErr
		fmt.Printf("[aidev-case] 第%d/%d次失败: %v\n", attempt, aidevCaseLoadAttempts, attemptErr)
	}

	return fmt.Errorf("案例页加载超时：%d次完整尝试均未匹配到就绪标志 %q: %w",
		aidevCaseLoadAttempts, aidevCaseReadyText, lastErr)
}

// simulateAidevCaseBrowsing 模拟指定时长的案例浏览。
// 最后5秒前滚回“开始实践”按钮；之后只移动鼠标，避免再次把按钮滚出视野。
func simulateAidevCaseBrowsing(page playwright.Page, startButton playwright.Locator, durationSeconds int) {
	if durationSeconds <= 0 {
		return
	}

	duration := time.Duration(durationSeconds) * time.Second
	startedAt := time.Now()
	restoreDelay := duration - 5*time.Second
	if restoreDelay < 0 {
		restoreDelay = 0
	}
	ticker := time.NewTicker(2 * time.Second)
	restoreTimer := time.NewTimer(restoreDelay)
	deadline := time.NewTimer(duration)
	defer ticker.Stop()
	defer restoreTimer.Stop()
	defer deadline.Stop()

	buttonRestored := false
	actions := 0
	fmt.Printf("[aidev-case] 模拟浏览%d秒，每2秒进行一次页面操作\n", durationSeconds)

	for {
		select {
		case <-restoreTimer.C:
			if err := startButton.ScrollIntoViewIfNeeded(playwright.LocatorScrollIntoViewIfNeededOptions{
				Timeout: playwright.Float(1000),
			}); err != nil {
				fmt.Printf("[aidev-case] 警告：未能提前滚回“开始实践”按钮位置: %v\n", err)
			} else {
				fmt.Println("[aidev-case] 已滚回“开始实践”按钮位置")
			}
			buttonRestored = true

		case <-ticker.C:
			if !buttonRestored {
				scrollAmount := 200 + rand.Intn(300)
				if _, err := page.Evaluate(fmt.Sprintf(`() => window.scrollBy({top: %d, behavior: 'smooth'})`, scrollAmount)); err != nil {
					fmt.Printf("[aidev-case] 警告：随机滚动失败: %v\n", err)
				}
			}

			x := float64(100 + rand.Intn(800))
			y := float64(100 + rand.Intn(600))
			if err := page.Mouse().Move(x, y); err != nil {
				fmt.Printf("[aidev-case] 警告：鼠标移动失败: %v\n", err)
			}
			actions++
			if actions%5 == 0 {
				fmt.Printf("[aidev-case] 浏览进度：%d/%d秒\n", int(time.Since(startedAt).Seconds()), durationSeconds)
			}

		case <-deadline.C:
			fmt.Println("[aidev-case] 浏览停留结束")
			return
		}
	}
}

// RunAidevCaseView 完成「体验AI云原生实践案例」（每日 +30 积分）。
//
// 打开已验证的案例页，先浏览，再发起码道启动请求并检查页面回执。
func RunAidevCaseView(sess *huawei.Session, headless bool, maxSeconds int) (map[string]any, error) {
	if _, err := newAidevClient(sess); err != nil {
		return nil, err
	}
	if maxSeconds <= 0 {
		maxSeconds = aidevCaseDefaultDwell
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

	practiceID := aidevDailyPracticeID
	caseURL := fmt.Sprintf("%s/skill-tree?practice=%s", aidevBase, practiceID)
	fmt.Printf("[aidev-case] 访问案例详情页: %s\n", caseURL)
	if err := waitForAidevCasePage(page, caseURL); err != nil {
		return nil, err
	}

	currentURL := page.URL()
	fmt.Printf("[aidev-case] 当前页面: %s\n", currentURL)

	// 顺序：步骤7先浏览，然后执行步骤5和步骤6。
	startButton := page.Locator("button:has-text('开始实践'), a:has-text('开始实践'), [role='button']:has-text('开始实践')").First()
	_ = page.BringToFront()
	dwell := aidevCaseDefaultDwell
	if maxSeconds < dwell {
		dwell = maxSeconds
	}

	// 步骤7：先浏览；第55秒滚回按钮，随后5秒不再向下滚动。
	simulateAidevCaseBrowsing(page, startButton, dwell)

	// 步骤5：读取标题，点击“开始实践”，只等待指定的本地码道请求提示。
	caseTitle := ""
	titleRes, _ := page.Evaluate(`() => {
		const selectors = ['h1', 'h2', '.title', '.case-title', '.practice-title', '[class*="title"]'];
		for (const sel of selectors) {
			const el = document.querySelector(sel);
			if (el && el.innerText && el.innerText.trim().length > 0) return el.innerText.trim();
		}
		return document.title || '';
	}`)
	if title, ok := titleRes.(string); ok && title != "" {
		caseTitle = title
		if len(caseTitle) > 50 {
			caseTitle = caseTitle[:50] + "..."
		}
	}
	fmt.Printf("[aidev-case] 案例标题: %s\n", caseTitle)
	fmt.Println("[aidev-case] 查找并点击【开始实践】按钮...")
	if err := startButton.Click(playwright.LocatorClickOptions{Timeout: playwright.Float(5000)}); err != nil {
		return nil, fmt.Errorf("点击【开始实践】按钮失败: %w", err)
	}
	fmt.Println("[aidev-case] 已点击【开始实践】按钮，等待本地码道请求提示")
	if err := page.GetByText(aidevStartRequestText, playwright.PageGetByTextOptions{}).First().WaitFor(
		playwright.LocatorWaitForOptions{
			State:   playwright.WaitForSelectorStateVisible,
			Timeout: playwright.Float(float64(aidevStartTextTimeout.Milliseconds())),
		},
	); err != nil {
		return nil, fmt.Errorf("点击【开始实践】后未找到提示 %q: %w", aidevStartRequestText, err)
	}
	fmt.Printf("[aidev-case] 已匹配提示：%s\n", aidevStartRequestText)

	// 步骤6：保持原页面和 DOM 不变，调用页面自身的 hidden 生命周期监听。
	// 实践中心在 visibilitychange 且 visibilityState 为 hidden 时上报 pageLeave。
	// 这里仅在派发事件期间临时覆盖 visibilityState，随后立即恢复，不导航、不切标签。
	launchAcknowledged := false
	page.WaitForTimeout(1000)
	lifecycleResult, lifecycleErr := page.Evaluate(`() => {
		const original = Object.getOwnPropertyDescriptor(document, 'visibilityState');
		try {
			Object.defineProperty(document, 'visibilityState', {
				configurable: true,
				get: () => 'hidden'
			});
			document.dispatchEvent(new Event('visibilitychange'));
			return true;
		} finally {
			if (original) {
				Object.defineProperty(document, 'visibilityState', original);
			} else {
				delete document.visibilityState;
			}
		}
	}`)
	if lifecycleErr != nil {
		fmt.Printf("[aidev-case] 警告：触发页面离开上报事件失败，继续任务: %v\n", lifecycleErr)
	} else {
		if sent, _ := lifecycleResult.(bool); sent {
			fmt.Println("[aidev-case] 已在当前页面触发 hidden 生命周期上报，等待5秒")
		} else {
			fmt.Println("[aidev-case] 页面离开事件未确认触发，继续等待5秒")
		}
		page.WaitForTimeout(5000)
		if err := page.GetByText(aidevStartSentText, playwright.PageGetByTextOptions{}).First().WaitFor(
			playwright.LocatorWaitForOptions{
				State:   playwright.WaitForSelectorStateVisible,
				Timeout: playwright.Float(5000),
			},
		); err != nil {
			fmt.Printf("[aidev-case] 警告：未找到启动回执 %q，继续任务: %v\n", aidevStartSentText, err)
		} else {
			launchAcknowledged = true
			fmt.Printf("[aidev-case] 已匹配启动回执：%s\n", aidevStartSentText)
		}
	}

	// 访问成长中心触发状态刷新
	fmt.Println("[aidev-case] 访问成长中心触发状态刷新")
	if err := VisitGrowCenterToRefresh(page); err != nil {
		fmt.Printf("[aidev-case] 警告：状态刷新失败: %v\n", err)
	}

	return map[string]any{
		"task_key":            aidevDailyCaseView,
		"done":                true,
		"practice_id":         practiceID,
		"case_title":          caseTitle,
		"case_url":            currentURL,
		"launch_acknowledged": launchAcknowledged,
		"msg":                 fmt.Sprintf("案例页加载成功，浏览%d秒，已发起本地码道请求", dwell),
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
	// 第一步：用华为云会话查找 GitCode 仓库链接
	// 根据任务描述，仓库是固定的：Lingxi-HandsOn/PracticeHub
	repoURL := "https://gitcode.com/Lingxi-HandsOn/PracticeHub"
	fmt.Printf("[aidev-issue] 目标仓库: %s\n", repoURL)

	// 第二步：使用 GitCode 会话创建 Issue
	// 必须用 GitCode 的 StorageState + Chrome UA，否则 GitCode WAF 会阻止访问
	gitcodeStatePath := filepath.Join(config.StateDir(), "gitcode_state.json")
	if _, err := os.Stat(gitcodeStatePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("GitCode 会话文件不存在，请先登录 GitCode: %s", gitcodeStatePath)
	}

	// 创建 GitCode 浏览器上下文（使用 Chrome UA，不能用 Firefox UA）
	br, ctx, err := browser.NewStorageContextUA(pw, gitcodeStatePath, headless, config.DefaultUA)
	if err != nil {
		return nil, fmt.Errorf("创建 GitCode 浏览器上下文失败: %w", err)
	}
	defer br.Close()
	defer ctx.Close()

	page, err := ctx.NewPage()
	if err != nil {
		return nil, err
	}

	// 先访问仓库首页，建立会话状态
	if _, err := page.Goto(repoURL, playwright.PageGotoOptions{Timeout: playwright.Float(30000)}); err != nil {
		return nil, fmt.Errorf("访问仓库首页失败: %w", err)
	}
	page.WaitForTimeout(2000)

	// 访问 Issues 列表页
	issuesListURL := strings.TrimSuffix(repoURL, "/") + "/issues"
	if _, err := page.Goto(issuesListURL, playwright.PageGotoOptions{Timeout: playwright.Float(30000)}); err != nil {
		return nil, fmt.Errorf("访问Issues列表失败: %w", err)
	}
	page.WaitForTimeout(2000)

	// 访问 Issue 创建页面
	issueURL := strings.TrimSuffix(repoURL, "/") + "/issues/new"
	fmt.Printf("[aidev-issue] Issue创建页面: %s\n", issueURL)
	if _, err := page.Goto(issueURL, playwright.PageGotoOptions{Timeout: playwright.Float(30000)}); err != nil {
		return nil, fmt.Errorf("打开Issue创建页面失败: %w", err)
	}

	// 等待输入框加载（表单是异步加载的）
	fmt.Println("[aidev-issue] 等待表单加载...")
	if _, err := page.WaitForSelector("input[type=text]", playwright.PageWaitForSelectorOptions{
		Timeout: playwright.Float(15000),
	}); err != nil {
		return nil, fmt.Errorf("表单加载超时: %w", err)
	}
	fmt.Println("[aidev-issue] 表单已加载")

	// 填写Issue标题和内容

	issueTitle := fmt.Sprintf("建议：优化实践案例体验 %s", time.Now().Format("2006-01-02"))

	issueBody := `感谢提供优秀的AI云原生实践平台！



建议：

1. 增加更多实践案例和教程

2. 优化案例的交互体验

3. 提供更详细的文档说明



期待平台越来越好！`

	// 先选择 Issue 类型（如果需要）
	// 填写标题（使用页面上看到的实际 placeholder）
	// 超简单方法：等待后直接用 Type 方法输入
	page.WaitForTimeout(5000)

	// 点击标题输入区域（触发焦点）
	page.Click("input[type=\"text\"]", playwright.PageClickOptions{Timeout: playwright.Float(5000)})
	page.WaitForTimeout(500)

	// 使用 Type 方法逐字符输入（模拟真人打字）
	page.Type("input[type=\"text\"]", issueTitle, playwright.PageTypeOptions{
		Delay: playwright.Float(50), // 每个字符间隔50ms
	})
	page.WaitForTimeout(1000)

	fmt.Println("[aidev-issue] 标题已输入（Type方法）")
	// 填写内容（使用 Type 方法，和标题一样）
	page.Click("[contenteditable=\"true\"]", playwright.PageClickOptions{Timeout: playwright.Float(5000)})
	page.WaitForTimeout(300)
	page.Type("[contenteditable=\"true\"]", issueBody, playwright.PageTypeOptions{
		Delay: playwright.Float(30),
	})
	fmt.Println("[aidev-issue] 内容已输入")
	page.WaitForTimeout(2000)
	page.WaitForTimeout(2000)
	// 调试：检查表单实际状态

	formDebug, _ := page.Evaluate(`() => {

		const titleInput = document.querySelector("input[name=\"issue[title]\"], input[placeholder*=\"标题\"], input[placeholder*=\"title\"], input[placeholder*=\"Title\"]");

		const bodyTextarea = document.querySelector("textarea[name=\"issue[description]\"], textarea[placeholder*=\"描述\"], textarea[placeholder*=\"content\"], textarea[placeholder*=\"Content\"], textarea[class*=\"markdown\"], textarea[class*=\"issue\"], div[contenteditable=\"true\"]");

		const submitBtn = Array.from(document.querySelectorAll("button, input[type=submit]")).find(btn => /提交|创建|submit|create|new issue/i.test((btn.innerText || btn.value || "").trim()));

		return {

			titleValue: titleInput ? titleInput.value : null,

			titleLength: titleInput ? titleInput.value.length : 0,

			bodyValue: bodyTextarea ? (bodyTextarea.value || bodyTextarea.textContent || "").substring(0, 50) : null,

			bodyLength: bodyTextarea ? (bodyTextarea.value || bodyTextarea.textContent || "").length : 0,

			submitDisabled: submitBtn ? submitBtn.disabled : null,

			errorMessages: Array.from(document.querySelectorAll(".error, .invalid, [class*=error], [class*=invalid]")).map(e => e.textContent.trim()).slice(0, 3)

		};

	}`)

	fmt.Printf("[aidev-issue] 表单状态: %+v\n", formDebug)
	page.WaitForTimeout(5000)

	// 提交Issue
	submitted := false
	submitRes, _ := page.Evaluate(`() => {
		// 查找提交按钮
		for (const btn of document.querySelectorAll('button, input[type=submit]')) {
			const t = (btn.innerText || btn.value || '').trim();
			if (/提交|创建|submit|create|new issue/i.test(t)) {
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
	page.WaitForTimeout(5000) // 等待页面跳转完成

	if submitted {
		// 验证 Issue 是否真的创建成功
		verifyRes, _ := page.Evaluate(`() => {
			const url = window.location.href;
			const title = document.title;
			// 检查是否跳转到 Issue 详情页
			if (/\/issues\/\d+/.test(url)) {
				return {success: true, url: url, title: title};
			}
			// 检查是否有错误消息
			const error = document.querySelector(".flash-error, .alert-danger, [class*=error]");
			if (error) {
				return {success: false, error: error.innerText, url: url};
			}
			// 检查是否还在创建页面（说明提交失败）
			if (url.includes("/issues/create")) {
				return {success: false, msg: "仍在创建页面，提交可能失败", url: url};
			}
			return {success: false, url: url, title: title};
		}`)
		if m, ok := verifyRes.(map[string]any); ok {
			if success, _ := m["success"].(bool); success {
				fmt.Printf("[aidev-issue] Issue 创建成功: %v\n", m["url"])
			} else {
				fmt.Printf("[aidev-issue] Issue 创建失败: %+v\n", m)
				submitted = false
			}
		}
		page.WaitForTimeout(5000) // 等待提交完成
	} else {
		// 调试：输出页面信息
		debugInfo, _ := page.Evaluate(`() => {
			const info = {
				url: window.location.href,
				title: document.title,
				buttonCount: document.querySelectorAll('button, input[type=submit]').length,
				buttons: []
			};
			// 收集所有按钮信息
			document.querySelectorAll('button, input[type=submit]').forEach(btn => {
				const text = (btn.innerText || btn.value || '').trim();
				const rect = btn.getBoundingClientRect();
				info.buttons.push({
					text: text.substring(0, 50),
					visible: rect.width > 0 && rect.height > 0,
					size: Math.round(rect.width) + 'x' + Math.round(rect.height)
				});
			});
			return info;
		}`)
		fmt.Printf("[aidev-issue] 调试信息: %+v\n", debugInfo)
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
