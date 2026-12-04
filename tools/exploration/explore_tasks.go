package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/playwright-community/playwright-go"

	"hwcloud/internal/browser"
	"hwcloud/internal/config"
	"hwcloud/internal/huawei"
)

// 探索华为云成长中心的未完成任务
// 目标：实际操作任务，观察交互流程，记录关键步骤

func main() {
	logFile, err := os.Create("/tmp/huawei_tasks_exploration.log")
	if err != nil {
		log.Fatal(err)
	}
	defer logFile.Close()

	logger := log.New(logFile, "", log.LstdFlags)

	// 同时输出到控制台和文件
	multiWriter := log.New(os.Stdout, "", log.LstdFlags)

	logBoth := func(format string, args ...interface{}) {
		msg := fmt.Sprintf(format, args...)
		multiWriter.Println(msg)
		logger.Println(msg)
	}

	logBoth("=" + strings.Repeat("=", 70))
	logBoth("华为云成长中心任务探索")
	logBoth("=" + strings.Repeat("=", 70))

	// 设置账号ID（使用你的账号）
	accountID := "17835751538"
	config.SetAccount(accountID)

	logBoth("📱 使用账号: %s", accountID)

	// 加载账号的华为云会话
	sess, err := huawei.LoadSession()
	if err != nil {
		logBoth("❌ 加载会话失败: %v", err)
		logBoth("   请先确保账号已登录（运行过手动登录或每日任务）")
		return
	}

	logBoth("✅ 会话已加载")

	// 确保 Playwright driver
	if err := browser.EnsureDriver(); err != nil {
		logBoth("❌ Playwright driver 初始化失败: %v", err)
		return
	}

	// 启动 Playwright
	pw, err := playwright.Run()
	if err != nil {
		logBoth("❌ Playwright 启动失败: %v", err)
		return
	}
	defer pw.Stop()

	logBoth("✅ Playwright 已启动")

	// 启动浏览器（非无头模式，可以看到）
	br, ctx, err := browser.NewHuaweiContext(pw, false) // false = 不使用无头模式
	if err != nil {
		logBoth("❌ 浏览器启动失败: %v", err)
		return
	}
	defer br.Close()
	defer ctx.Close()

	logBoth("✅ 浏览器已启动（可见模式）")

	// 创建页面
	page, err := ctx.NewPage()
	if err != nil {
		logBoth("❌ 创建页面失败: %v", err)
		return
	}

	// 访问成长中心
	logBoth("\n🌐 访问华为云成长中心...")
	growURL := huawei.GrowBase + "/"

	_, err = page.Goto(growURL, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateDomcontentloaded,
		Timeout:   playwright.Float(90000),
	})
	if err != nil {
		logBoth("❌ 访问失败: %v", err)
		return
	}

	logBoth("✅ 页面已加载: %s", page.URL())

	// 等待页面渲染
	page.WaitForTimeout(8000)

	// 滚动加载所有任务卡片
	logBoth("\n📜 滚动页面加载任务...")
	for i := 0; i < 5; i++ {
		page.Evaluate(`() => window.scrollTo(0, document.body.scrollHeight)`)
		page.WaitForTimeout(2000)
		page.Evaluate(`() => window.scrollTo(0, 0)`)
		page.WaitForTimeout(1000)
	}

	// 获取页面内容
	bodyText, _ := page.Locator("body").InnerText()
	logBoth("\n📄 页面内容长度: %d 字符", len(bodyText))

	// 保存截图
	screenshotPath := "/tmp/huawei_grow_explore.png"
	page.Screenshot(playwright.PageScreenshotOptions{
		Path:     playwright.String(screenshotPath),
		FullPage: playwright.Bool(true),
	})
	logBoth("📸 截图已保存: %s", screenshotPath)

	// 查找未完成的任务
	logBoth("\n" + strings.Repeat("=", 70))
	logBoth("🔍 查找未完成的任务...")
	logBoth(strings.Repeat("=", 70))

	// 检查关键任务是否出现
	tasks := []string{
		"Star一个鸿蒙案例代码仓",
		"体验AI云原生实践案例",
		"每周实践一次鸿蒙案例",
		"给AI云原生开发实践中心提Issue",
		"在开发者作品展览馆中发布作品",
	}

	for _, taskName := range tasks {
		if strings.Contains(bodyText, taskName) {
			logBoth("   ✅ 找到任务: %s", taskName)
		} else {
			logBoth("   ⚠️  未找到: %s", taskName)
		}
	}

	// 查找所有"去完成"按钮
	logBoth("\n🎯 查找\"去完成\"按钮...")

	result, _ := page.Evaluate(`() => {
		const buttons = [];
		const elements = document.querySelectorAll('button, a, div[role="button"]');

		for (const el of elements) {
			const text = (el.innerText || '').trim();
			if (text && (text.includes('去完成') || text.includes('立即完成') || text.includes('去做'))) {
				const rect = el.getBoundingClientRect();
				if (rect.width > 20 && rect.height > 10) {
					// 找到父级任务卡片的标题
					let taskTitle = '';
					let parent = el.parentElement;
					for (let i = 0; i < 10 && parent; i++) {
						const parentText = parent.innerText || '';
						if (parentText.length > text.length && parentText.length < 200) {
							taskTitle = parentText.split('\n')[0];
							break;
						}
						parent = parent.parentElement;
					}

					buttons.push({
						text: text,
						taskTitle: taskTitle,
						x: Math.round(rect.x),
						y: Math.round(rect.y),
						visible: rect.width > 0 && rect.height > 0
					});
				}
			}
		}
		return buttons;
	}`)

	if btns, ok := result.([]interface{}); ok && len(btns) > 0 {
		logBoth("\n找到 %d 个\"去完成\"按钮:", len(btns))
		for i, btnData := range btns {
			if btnMap, ok := btnData.(map[string]interface{}); ok {
				logBoth("   %d. 按钮文字: %v", i+1, btnMap["text"])
				if taskTitle, ok := btnMap["taskTitle"].(string); ok && taskTitle != "" {
					logBoth("      任务: %s", taskTitle)
				}
				logBoth("      位置: (%v, %v)", btnMap["x"], btnMap["y"])
			}
		}
	} else {
		logBoth("   未找到\"去完成\"按钮")
	}

	// 保持浏览器打开，允许手动探索
	logBoth("\n" + strings.Repeat("=", 70))
	logBoth("⏸️  浏览器将保持打开状态")
	logBoth("   你可以手动点击任务，观察交互流程")
	logBoth("   特别关注：")
	logBoth("   1. Star一个鸿蒙案例代码仓 - 看需要点什么、跳转到哪里")
	logBoth("   2. 体验AI云原生实践案例 - 观察完成条件")
	logBoth("   3. 每周实践一次鸿蒙案例 - 确认编译完成的标志")
	logBoth("   4. 给AI云原生提Issue - 记录提交流程")
	logBoth("\n   按 Ctrl+C 结束探索")
	logBoth(strings.Repeat("=", 70))

	// 保持10分钟
	for i := 0; i < 60; i++ {
		time.Sleep(10 * time.Second)
		currentURL := page.URL()
		if currentURL != growURL {
			logBoth("[%s] 当前页面: %s", time.Now().Format("15:04:05"), currentURL)
		}
	}

	logBoth("\n✅ 探索结束")
	logBoth("📄 详细日志已保存: /tmp/huawei_tasks_exploration.log")
}
