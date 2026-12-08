package task

import (
	"fmt"
	"strings"
	"time"

	"github.com/playwright-community/playwright-go"

	"hwcloud/internal/browser"
	"hwcloud/internal/huawei"
)

// 鸿蒙实践中心「云端实践」(+100/周)。平台通过 DevSpace 内部上报，不能直接调用 submit。
// evaluator 使用 external_report，直接请求 submit 会收到 403 browser_submit_not_allowed；
// 必须在 DevSpace 里完成平台要求的操作，随后由平台自己上报成长中心。
const (
	// 旧版 /ai-devspace/beta/harmony-practice-center 入口已失效，会提示「未找到 AI 开发者空间模板」。
	// 新版官方版本选择页能生成当前有效的 DevSpace 参数，优先从这里选择「体验版」进入。
	// 体验版启动较快且不消耗核时；下面的固定链接仅是页面结构变化时的兜底，参数可能随平台更新。
	harmonyVersionSelectURL    = "https://harmonybp.developer.huaweicloud.com/cloud/version-select?repo_name=HarmonyOS-APPTMPL-Takeaway&repo_url=https%3A%2F%2Fgitcode.com%2Fharmony-practice-center%2FHarmonyOS-APPTMPL-Takeaway"
	devSpaceExperienceFallback = "https://devstation.developer.huaweicloud.com/aidevspace?dc=fI-_SjNBFEdfZbn1Lkzy5d83rVUeQCwkxZ3ZG3dk584wM7ugy4JgpZVoZWNto1ZiCiEv40p8C0kewPIHPzjndMBoCSR83zwMn1fZz2a7u38cXp92H-9fm5dhe52dkDpeQg66iclZc4nJOI4gO0BTUhs9atovXSEz1SChpJZq5ylADqWzaHhZgoTpQqsRrcf_9HQy0Qv1fz4bkZqLsZ4IMZ9NIYcaG9YVyNMOvAsJ5GghhOhXOTBReeR4bYIFucY6Ug4xkY-Hc43qQB7u3obb5z8rnLXIe51zpwritrDIeEYha3xWYbCOLwofUCejqdDEiQL0q77vfwMAAP__&dc_sign=7e4ad04ecf1b8e334b2ecd0b45046913a9b8b48ceac5690b0d19313e98043717"
)

// 完成状态只认成长中心个人任务的 task_tag；页面文案和项目状态不能代替平台记账结果。
// 必须读 PersonalTasks：Tasks() 还会按公共任务目录过滤，可能漏掉成长中心内部任务。
func growWeeklyCloudPracticeDone() bool {
	session, err := huawei.NewGrowSession()
	if err != nil {
		return false
	}
	tasks, err := session.PersonalTasks()
	if err != nil {
		return false
	}
	for _, item := range tasks {
		if item.TaskTag == huawei.TagHMWeeklyCase && item.Finished() {
			return true
		}
	}
	return false
}

// RunCloudPractice 通过新版版本选择页启动体验版 DevSpace，并以成长中心 task_tag 确认完成。
// Web 的单项和周常入口传 headless=false；VPS 服务配置的 DISPLAY 指向 VNC 会话，
// 因此启动的 Chromium 保持可见，便于观察页面实际走到哪一步。
func RunCloudPractice(headless bool) (map[string]any, error) {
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

	// 先走官方版本选择页，点击「体验版」和「立即进入」，让站点生成当前的登录与环境参数。
	enteredDevSpace := false
	if _, err := page.Goto(harmonyVersionSelectURL, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateDomcontentloaded,
		Timeout:   playwright.Float(60000),
	}); err == nil {
		page.WaitForTimeout(3000)
		experienceCard := page.Locator(`.ver-card:has-text("体验版")`).First()
		if count, _ := experienceCard.Count(); count > 0 {
			_ = experienceCard.Click(playwright.LocatorClickOptions{Timeout: playwright.Float(6000)})
			page.WaitForTimeout(500)
			enterButton := page.Locator(`button:has-text("立即进入")`).First()
			if count, _ := enterButton.Count(); count > 0 {
				_ = enterButton.Click(playwright.LocatorClickOptions{Timeout: playwright.Float(6000)})
				for i := 0; i < 15; i++ {
					page.WaitForTimeout(1000)
					if strings.Contains(page.URL(), "devstation.developer.huaweicloud.com") {
						enteredDevSpace = true
						break
					}
				}
			}
		}
	}
	// 页面结构变动或自动点击未能跳转时，使用参考项目记录的体验版链接兜底。
	if !enteredDevSpace {
		if _, err := page.Goto(devSpaceExperienceFallback, playwright.PageGotoOptions{
			WaitUntil: playwright.WaitUntilStateDomcontentloaded,
			Timeout:   playwright.Float(90000),
		}); err != nil {
			return nil, fmt.Errorf("打开 DevSpace 失败: %v", err)
		}
	}
	page.WaitForTimeout(10000)

	// 「临时凭据自动配置」的同意弹窗是环境启动前提；不授权时页面会一直停在这里。
	agreed := false
	for _, label := range []string{"同意", "同意并继续"} {
		for _, selector := range []string{
			`button:has-text("%s")`,
			`.el-button:has-text("%s")`,
			`[class*="dialog"] button:has-text("%s")`,
			`[class*="modal"] button:has-text("%s")`,
		} {
			button := page.Locator(fmt.Sprintf(selector, label)).First()
			if count, _ := button.Count(); count == 0 {
				continue
			}
			if visible, _ := button.IsVisible(); !visible {
				continue
			}
			if err := button.Click(playwright.LocatorClickOptions{Timeout: playwright.Float(6000)}); err == nil {
				agreed = true
				break
			}
		}
		if agreed {
			break
		}
	}

	// 工作区由容器和 iframe 异步加载。等「新建项目/项目管理/进入开发环境」等工作区标志，
	// 不能只凭容器顶栏或「环境准备中」文字判断就绪。最长等待 5 分钟。
	// 环境启动过程中可能盖有版本更新弹窗，安全地关闭「取消/稍后」类选项后再继续判定；
	// 模板错误和 SSO 登录跳转要立即记录，避免把明确故障误报为普通超时。
	ready := false
	deadline := time.Now().Add(5 * time.Minute)
	lastText := ""
	dismissedUpgrade := false
	loginRedirected := false
	templateError := ""
	growCredited := false
	for time.Now().Before(deadline) {
		page.WaitForTimeout(4000)
		if isHuaweiLoginURL(page.URL()) {
			loginRedirected = true
			break
		}
		if !agreed {
			for _, label := range []string{"同意", "同意并继续"} {
				button := page.Locator(fmt.Sprintf(`button:has-text("%s")`, label)).First()
				if visible, _ := button.IsVisible(); !visible {
					continue
				}
				if err := button.Click(playwright.LocatorClickOptions{Timeout: playwright.Float(4000)}); err == nil {
					agreed = true
					time.Sleep(2 * time.Second)
					break
				}
			}
		}
		if !dismissedUpgrade {
			for _, label := range []string{"取消", "稍后", "以后再说", "关闭"} {
				for _, selector := range []string{
					`[class*="dialog"] button:has-text("%s")`,
					`[class*="modal"] button:has-text("%s")`,
				} {
					button := page.Locator(fmt.Sprintf(selector, label)).First()
					if visible, _ := button.IsVisible(); !visible {
						continue
					}
					if body, _ := page.Locator("body").InnerText(); strings.Contains(body, "新建项目") {
						continue
					}
					if err := button.Click(playwright.LocatorClickOptions{Timeout: playwright.Float(4000)}); err == nil {
						dismissedUpgrade = true
						time.Sleep(1500 * time.Millisecond)
						break
					}
				}
				if dismissedUpgrade {
					break
				}
			}
		}

		allText := ""
		workspaceFrameReady := false
		for _, frame := range page.Frames() {
			text, err := frame.Locator("body").InnerText()
			if err != nil || strings.TrimSpace(text) == "" {
				continue
			}
			allText += "\n" + text
			if strings.Contains(text, "新建项目") || strings.Contains(text, "项目管理") ||
				strings.Contains(text, "进入开发环境") || strings.Contains(text, "CodeArts CLI") {
				workspaceFrameReady = true
			}
		}
		lastText = allText
		if strings.Contains(allText, "未找到AI开发者空间模板") || strings.Contains(allText, "模板不存在") || strings.Contains(allText, "连接错误") {
			templateError = "DevSpace 模板连接错误：" + clipRunes(strings.ReplaceAll(allText, "\n", " "), 100)
			break
		}
		if growWeeklyCloudPracticeDone() {
			ready = true
			growCredited = true
			break
		}
		if workspaceFrameReady {
			ready = true
			break
		}
		if strings.Contains(allText, "环境准备中") || strings.Contains(allText, "环境启动中") || strings.Contains(allText, "正在准备") {
			continue
		}
		if strings.Contains(allText, "剩余时长") || strings.Contains(allText, "剩余核时") || strings.Contains(allText, "当前环境运行中") {
			continue
		}
	}

	// 关键触发：工作区内预填了鸿蒙案例，点击「创建」提交项目后由平台在 DevSpace 内自动上报。
	// 2026-12 参考流程实测通常约 10 秒出现积分；这里最长轮询 60 秒，并以个人任务 tag 核验。
	createdProject := false
	enteredIDE := false
	if ready && !growCredited {
		for _, frame := range page.Frames() {
			text, _ := frame.Locator("body").InnerText()
			if !strings.Contains(text, "新建项目") {
				continue
			}
			for _, label := range []string{"创建", "立即创建", "确定", "提交"} {
				button := frame.Locator(fmt.Sprintf(`button:has-text("%s")`, label)).Last()
				if count, _ := button.Count(); count == 0 {
					continue
				}
				_ = button.ScrollIntoViewIfNeeded()
				page.WaitForTimeout(300)
				if err := button.Click(playwright.LocatorClickOptions{Timeout: playwright.Float(6000)}); err == nil {
					createdProject = true
					fmt.Printf("[cloud-practice] 已在工作区点击「%s」创建实践项目\n", label)
					break
				}
			}
			if createdProject {
				break
			}
		}

		// 有些页面还会出现「进入开发环境」；顺带点击可继续触发 CodeArts CLI 侧上报。
		checkDeadline := time.Now().Add(60 * time.Second)
		for time.Now().Before(checkDeadline) {
			page.WaitForTimeout(5000)
			if growWeeklyCloudPracticeDone() {
				growCredited = true
				break
			}
			if enteredIDE {
				continue
			}
			for _, frame := range page.Frames() {
				button := frame.Locator(`button:has-text("进入开发环境"), a:has-text("进入开发环境")`).First()
				if count, _ := button.Count(); count == 0 {
					continue
				}
				if visible, _ := button.IsVisible(); !visible {
					continue
				}
				if err := button.Click(playwright.LocatorClickOptions{Timeout: playwright.Float(6000)}); err == nil {
					enteredIDE = true
					fmt.Println("[cloud-practice] 已点击「进入开发环境」")
					break
				}
			}
		}

		// 若 60 秒内未同步，访问成长中心触发状态刷新后再查一次；仍未完成时返回 pending_sync，
		// 交由面板已有的延迟复核队列继续查询，不要因此重复创建项目。
		if !growCredited {
			_ = VisitGrowCenterToRefresh(page)
			page.WaitForTimeout(5000)
			growCredited = growWeeklyCloudPracticeDone()
		}
	}

	projectComplete := growCredited
	msg := "环境未在 5 分钟内就绪（DevSpace 侧较慢，可稍后重试）"
	if templateError != "" {
		msg = templateError
	} else if loginRedirected {
		msg = "DevSpace 跳转到了登录页（SSO 会话未同步，可先保活或重登后重试）"
	} else if ready && projectComplete {
		msg = "DevSpace 体验环境已创建项目并完成核验 (+100)"
	} else if ready && (createdProject || enteredIDE) {
		msg = "已在 DevSpace 创建项目并进入开发环境，等待华为云异步同步积分"
	} else if ready {
		msg = "DevSpace 环境已就绪，但未检测到新建项目按钮或同步延迟（可稍后重试）"
	}

	if ready {
		fmt.Println("[cloud-practice] 访问华为云成长中心触发状态刷新")
		if err := VisitGrowCenterToRefresh(page); err != nil {
			fmt.Printf("[cloud-practice] 警告：状态刷新失败: %v\n", err)
		} else {
			fmt.Println("[cloud-practice] ✓ 状态刷新完成")
		}
	}

	out := map[string]any{
		"ok":                ready && projectComplete,
		"pending_sync":      ready && !projectComplete && (createdProject || enteredIDE),
		"agreed":            agreed,
		"env_ready":         ready,
		"created_project":   createdProject,
		"entered_ide":       enteredIDE,
		"project_complete":  projectComplete,
		"dismissed_upgrade": dismissedUpgrade,
		"final_url":         page.URL(),
		"msg":               msg,
	}
	if !ready && lastText != "" {
		out["page_hint"] = clipRunes(lastText, 300)
	}
	return out, nil
}

func isHuaweiLoginURL(url string) bool {
	value := strings.ToLower(strings.TrimSpace(url))
	return strings.Contains(value, "auth.huaweicloud.com") ||
		strings.Contains(value, "id1.cloud.huawei.com") ||
		strings.Contains(value, "uniportal") ||
		strings.Contains(value, "/authui/")
}

func clipRunes(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "…"
}
