package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/playwright-community/playwright-go"

	"hwcloud/internal/browser"
	"hwcloud/internal/config"
	"hwcloud/internal/huawei"
)

// 自动探索华为云成长中心的未完成任务
// 自动点击、记录、截图每个任务的完整流程

func main() {
	logDir := "/tmp/huawei_exploration"
	os.MkdirAll(logDir, 0755)

	logFile, err := os.Create(filepath.Join(logDir, "exploration.log"))
	if err != nil {
		log.Fatal(err)
	}
	defer logFile.Close()

	logger := log.New(logFile, "", log.LstdFlags)
	multiWriter := log.New(os.Stdout, "", log.LstdFlags)

	logBoth := func(format string, args ...interface{}) {
		msg := fmt.Sprintf(format, args...)
		multiWriter.Println(msg)
		logger.Println(msg)
	}

	logBoth("=" + strings.Repeat("=", 70))
	logBoth("华为云成长中心任务自动探索")
	logBoth("时间: %s", time.Now().Format("2006-01-02 15:04:05"))
	logBoth("=" + strings.Repeat("=", 70))

	// 设置账号
	accountID := "17835751538"
	config.SetAccount(accountID)
	logBoth("📱 使用账号: %s", accountID)

	// 加载会话
	sess, err := huawei.LoadSession()
	if err != nil {
		logBoth("❌ 加载会话失败: %v", err)
		logBoth("   请先确保账号已登录")
		return
	}
	logBoth("✅ 会话已加载")

	// 初始化Playwright
	if err := browser.EnsureDriver(); err != nil {
		logBoth("❌ Playwright driver 初始化失败: %v", err)
		return
	}

	pw, err := playwright.Run()
	if err != nil {
		logBoth("❌ Playwright 启动失败: %v", err)
		return
	}
	defer pw.Stop()

	// 启动浏览器（可见模式）
	br, ctx, err := browser.NewHuaweiContext(pw, false)
	if err != nil {
		logBoth("❌ 浏览器启动失败: %v", err)
		return
	}
	defer br.Close()
	defer ctx.Close()

	logBoth("✅ 浏览器已启动（可见模式）")

	page, err := ctx.NewPage()
	if err != nil {
		logBoth("❌ 创建页面失败: %v", err)
		return
	}

	// 访问成长中心
	growURL := huawei.GrowBase + "/"
	logBoth("\n🌐 访问: %s", growURL)

	_, err = page.Goto(growURL, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateDomcontentloaded,
		Timeout:   playwright.Float(90000),
	})
	if err != nil {
		logBoth("❌ 访问失败: %v", err)
		return
	}

	page.WaitForTimeout(8000)

	// 滚动加载所有任务
	logBoth("\n📜 滚动页面加载所有任务...")
	for i := 0; i < 5; i++ {
		page.Evaluate(`() => window.scrollTo(0, document.body.scrollHeight)`)
		page.WaitForTimeout(2000)
	}
	page.Evaluate(`() => window.scrollTo(0, 0)`)
	page.WaitForTimeout(2000)

	// 保存初始截图
	screenshotPath := filepath.Join(logDir, "00_initial.png")
	page.Screenshot(playwright.PageScreenshotOptions{
		Path:     playwright.String(screenshotPath),
		FullPage: playwright.Bool(true),
	})
	logBoth("📸 初始截图: %s", screenshotPath)

	// 查找需要探索的任务
	targetTasks := []string{
		"Star一个鸿蒙案例代码仓",
		"体验AI云原生实践案例",
		"每周实践一次鸿蒙案例",
		"给AI云原生开发实践中心提Issue",
	}

	logBoth("\n" + strings.Repeat("=", 70))
	logBoth("🎯 开始自动探索任务")
	logBoth(strings.Repeat("=", 70))

	// 获取所有"去完成"按钮及其关联任务
	buttons := findTaskButtons(page, logBoth)

	for idx, btn := range buttons {
		taskName := btn["taskTitle"].(string)

		// 检查是否是我们要探索的目标任务
		isTarget := false
		for _, target := range targetTasks {
			if strings.Contains(taskName, target) || strings.Contains(target, taskName) {
				isTarget = true
				break
			}
		}

		if !isTarget && taskName != "" {
			logBoth("\n⏭️  跳过非目标任务: %s", taskName)
			continue
		}

		logBoth("\n" + strings.Repeat("-", 70))
		logBoth("📌 任务 %d: %s", idx+1, taskName)
		logBoth(strings.Repeat("-", 70))

		// 重新查找按钮（防止页面更新后元素失效）
		buttons = findTaskButtons(page, logBoth)
		if idx >= len(buttons) {
			logBoth("⚠️  按钮索引超出范围，跳过")
			continue
		}

		// 点击"去完成"按钮
		buttonText := buttons[idx]["text"].(string)
		logBoth("🖱️  点击按钮: %s", buttonText)

		// 使用JavaScript点击（更可靠）
		clickResult, err := page.Evaluate(fmt.Sprintf(`() => {
			const buttons = Array.from(document.querySelectorAll('button, a, div[role="button"]'));
			const btn = buttons.find(el => {
				const text = (el.innerText || '').trim();
				return text && (text.includes('去完成') || text.includes('立即完成') || text.includes('去做'));
			});
			if (btn) {
				btn.click();
				return 'clicked';
			}
			return 'not_found';
		}`))

		if err != nil || clickResult != "clicked" {
			logBoth("⚠️  点击失败: %v", err)
			continue
		}

		// 等待页面跳转或变化
		page.WaitForTimeout(5000)

		currentURL := page.URL()
		logBoth("📍 当前URL: %s", currentURL)

		// 截图当前状态
		taskScreenshot := filepath.Join(logDir, fmt.Sprintf("%02d_%s.png", idx+1, sanitizeFilename(taskName)))
		page.Screenshot(playwright.PageScreenshotOptions{
			Path:     playwright.String(taskScreenshot),
			FullPage: playwright.Bool(true),
		})
		logBoth("📸 任务截图: %s", taskScreenshot)

		// 获取页面文本内容
		bodyText, _ := page.Locator("body").InnerText()

		// 保存页面内容
		contentFile := filepath.Join(logDir, fmt.Sprintf("%02d_%s_content.txt", idx+1, sanitizeFilename(taskName)))
		os.WriteFile(contentFile, []byte(bodyText), 0644)
		logBoth("📝 页面内容: %s", contentFile)

		// 分析页面内容，查找关键信息
		analyzeTaskPage(taskName, currentURL, bodyText, logBoth)

		// 等待观察
		logBoth("⏳ 等待10秒观察页面变化...")
		for i := 0; i < 10; i++ {
			time.Sleep(1 * time.Second)
			newURL := page.URL()
			if newURL != currentURL {
				logBoth("   URL变化: %s", newURL)
				currentURL = newURL
			}
		}

		// 检查是否需要点击确认/同意等按钮
		checkAndClickCommonButtons(page, logBoth)

		// 再次截图（操作后状态）
		afterScreenshot := filepath.Join(logDir, fmt.Sprintf("%02d_%s_after.png", idx+1, sanitizeFilename(taskName)))
		page.Screenshot(playwright.PageScreenshotOptions{
			Path:     playwright.String(afterScreenshot),
			FullPage: playwright.Bool(true),
		})
		logBoth("📸 操作后截图: %s", afterScreenshot)

		// 返回成长中心主页
		logBoth("🔙 返回成长中心...")
		page.Goto(growURL, playwright.PageGotoOptions{
			WaitUntil: playwright.WaitUntilStateDomcontentloaded,
			Timeout:   playwright.Float(60000),
		})
		page.WaitForTimeout(5000)
	}

	logBoth("\n" + strings.Repeat("=", 70))
	logBoth("✅ 探索完成")
	logBoth("=" + strings.Repeat("=", 70))
	logBoth("\n📂 所有文件保存在: %s", logDir)
	logBoth("   - exploration.log: 详细日志")
	logBoth("   - *.png: 各步骤截图")
	logBoth("   - *_content.txt: 页面文本内容")
}

func findTaskButtons(page playwright.Page, logFunc func(string, ...interface{})) []map[string]interface{} {
	result, _ := page.Evaluate(`() => {
		const buttons = [];
		const elements = document.querySelectorAll('button, a, div[role="button"]');

		for (const el of elements) {
			const text = (el.innerText || '').trim();
			if (text && (text.includes('去完成') || text.includes('立即完成') || text.includes('去做'))) {
				const rect = el.getBoundingClientRect();
				if (rect.width > 20 && rect.height > 10) {
					let taskTitle = '';
					let parent = el.parentElement;
					for (let i = 0; i < 10 && parent; i++) {
						const parentText = parent.innerText || '';
						if (parentText.length > text.length && parentText.length < 300) {
							const lines = parentText.split('\n');
							taskTitle = lines[0] || '';
							break;
						}
						parent = parent.parentElement;
					}

					buttons.push({
						text: text,
						taskTitle: taskTitle,
						x: Math.round(rect.x),
						y: Math.round(rect.y)
					});
				}
			}
		}
		return buttons;
	}`)

	var buttons []map[string]interface{}
	if btns, ok := result.([]interface{}); ok {
		for _, btn := range btns {
			if btnMap, ok := btn.(map[string]interface{}); ok {
				buttons = append(buttons, btnMap)
			}
		}
	}

	logFunc("\n找到 %d 个\"去完成\"按钮", len(buttons))
	for i, btn := range buttons {
		logFunc("   %d. %s - %s", i+1, btn["text"], btn["taskTitle"])
	}

	return buttons
}

func analyzeTaskPage(taskName, url, content string, logFunc func(string, ...interface{})) {
	logFunc("\n🔍 分析任务页面:")
	logFunc("   任务: %s", taskName)
	logFunc("   URL: %s", url)
	logFunc("   内容长度: %d 字符", len(content))

	// 查找关键词
	keywords := map[string][]string{
		"成功标志": {"编译成功", "构建成功", "Build Success", "任务完成", "SUCCESS", "已完成", "Complete"},
		"进行中":   {"环境准备中", "正在加载", "加载中", "创建中", "启动中", "编译中"},
		"错误":    {"失败", "错误", "Error", "Failed", "超时", "Timeout"},
		"操作按钮": {"同意", "确认", "提交", "发布", "Star", "点赞", "关注"},
	}

	for category, words := range keywords {
		found := []string{}
		for _, word := range words {
			if strings.Contains(content, word) {
				found = append(found, word)
			}
		}
		if len(found) > 0 {
			logFunc("   [%s] %v", category, found)
		}
	}

	// 特定任务的分析
	switch {
	case strings.Contains(taskName, "Star") || strings.Contains(taskName, "鸿蒙案例"):
		logFunc("\n   💡 Star任务分析:")
		if strings.Contains(url, "gitcode.com") {
			logFunc("      ✓ 已跳转到GitCode")
		}
		if strings.Contains(content, "Star") || strings.Contains(content, "星标") {
			logFunc("      ✓ 页面包含Star相关内容")
		}

	case strings.Contains(taskName, "AI云原生") || strings.Contains(taskName, "实践案例"):
		logFunc("\n   💡 AI云原生任务分析:")
		if strings.Contains(url, "devstation") || strings.Contains(url, "devspace") {
			logFunc("      ✓ 已进入DevSpace环境")
		}
		if strings.Contains(content, "剩余核时") {
			logFunc("      ✓ 环境已启动")
		}

	case strings.Contains(taskName, "每周实践") || strings.Contains(taskName, "鸿蒙案例"):
		logFunc("\n   💡 鸿蒙每周实践分析:")
		if strings.Contains(content, "环境准备中") {
			logFunc("      ⏳ 环境正在准备")
		}
		if strings.Contains(content, "剩余核时") {
			logFunc("      ✓ 环境已就绪")
		}
		if strings.Contains(content, "编译成功") || strings.Contains(content, "构建成功") {
			logFunc("      ✅ 编译已完成 - 这是任务完成的关键标志！")
		}

	case strings.Contains(taskName, "Issue"):
		logFunc("\n   💡 Issue提交任务分析:")
		if strings.Contains(url, "issues") {
			logFunc("      ✓ 已进入Issue页面")
		}
		if strings.Contains(content, "提交") || strings.Contains(content, "发布") {
			logFunc("      ✓ 找到提交按钮")
		}
	}
}

func checkAndClickCommonButtons(page playwright.Page, logFunc func(string, ...interface{})) {
	commonButtons := []string{"同意", "确认", "我知道了", "继续", "开始", "允许"}

	for _, btnText := range commonButtons {
		result, _ := page.Evaluate(fmt.Sprintf(`() => {
			const buttons = Array.from(document.querySelectorAll('button, a, .el-button'));
			const btn = buttons.find(el => {
				const text = (el.innerText || '').trim();
				return text === '%s' || text.includes('%s');
			});
			if (btn && btn.offsetParent !== null) {
				btn.click();
				return 'clicked';
			}
			return 'not_found';
		}`, btnText, btnText))

		if result == "clicked" {
			logFunc("   🖱️  自动点击: %s", btnText)
			page.WaitForTimeout(2000)
		}
	}
}

func sanitizeFilename(name string) string {
	// 替换文件名中的非法字符
	replacer := strings.NewReplacer(
		"/", "_",
		"\\", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
		" ", "_",
	)
	name = replacer.Replace(name)
	if len(name) > 50 {
		name = name[:50]
	}
	return name
}
