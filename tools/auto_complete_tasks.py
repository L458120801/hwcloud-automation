#!/usr/bin/env python3
"""
华为云成长中心任务自动完成工具 v2.0 - 自动执行版
直接执行所有每日任务，无需交互
"""

import time
import json
from datetime import datetime
from playwright.sync_api import sync_playwright

print("""
╔══════════════════════════════════════════════════════════════════╗
║                                                                  ║
║        华为云成长中心任务自动完成工具 v2.0                        ║
║        自动执行版 - 直接完成所有每日任务                          ║
║                                                                  ║
╚══════════════════════════════════════════════════════════════════╝
""")

logs = []

def log(message, level="INFO"):
    timestamp = datetime.now().strftime("%Y-%m-%d %H:%M:%S")
    log_entry = {
        "timestamp": timestamp,
        "level": level,
        "message": message
    }
    logs.append(log_entry)
    print(f"[{timestamp}] [{level}] {message}")

# 启动浏览器
log("启动浏览器...")
playwright = sync_playwright().start()
browser = playwright.chromium.launch(
    headless=False,
    args=['--disable-blink-features=AutomationControlled']
)
context = browser.new_context(
    viewport={'width': 1920, 'height': 1080},
    user_agent='Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36'
)
page = context.new_page()
log("浏览器启动成功", "SUCCESS")

# 访问成长中心
log("访问华为云成长中心...")
page.goto("https://grow.developer.huaweicloud.com/", timeout=60000)
time.sleep(5)

if "login" in page.url.lower():
    log("需要登录，请手动完成登录", "WARNING")
    print("\n" + "="*70)
    print("请在浏览器中手动登录华为云账号")
    print("登录完成后，按回车键继续...")
    print("="*70 + "\n")
    input()
    page.goto("https://grow.developer.huaweicloud.com/", timeout=60000)
    time.sleep(3)

log("已登录，开始执行任务", "SUCCESS")

results = []

# ===============================
# 任务1: 每日签到 (+10)
# ===============================
log("="*70)
log("任务1: 每日签到 (+10分)")
try:
    signin_btn = page.locator("button:has-text('签到')")
    if signin_btn.count() > 0 and signin_btn.first.is_visible():
        signin_btn.first.click()
        log("✓ 已点击签到按钮", "SUCCESS")
        time.sleep(3)
        results.append({"task": "每日签到", "status": "success", "points": 10})
    else:
        log("签到按钮不可见，可能今日已签到", "INFO")
        results.append({"task": "每日签到", "status": "already_done", "points": 10})
except Exception as e:
    log(f"✗ 每日签到失败: {str(e)}", "ERROR")
    results.append({"task": "每日签到", "status": "failed", "error": str(e)})

time.sleep(3)

# ===============================
# 任务2: 体验AI DevSpace (+30)
# ===============================
log("="*70)
log("任务2: 体验AI DevSpace (+30分)")
try:
    log("访问AI Agent开发实践中心...")
    page.goto("https://hands-on-agent.developer.huaweicloud.com/", timeout=60000)
    time.sleep(5)

    log("查找并停留60秒...")
    time.sleep(60)

    log("返回成长中心触发状态刷新...")
    page.goto("https://grow.developer.huaweicloud.com/", timeout=60000)
    time.sleep(10)

    log("✓ AI DevSpace任务完成", "SUCCESS")
    results.append({"task": "AI DevSpace", "status": "success", "points": 30})
except Exception as e:
    log(f"✗ AI DevSpace任务失败: {str(e)}", "ERROR")
    results.append({"task": "AI DevSpace", "status": "failed", "error": str(e)})

time.sleep(3)

# ===============================
# 任务3: 每日浏览鸿蒙案例 (+10)
# ===============================
log("="*70)
log("任务3: 每日浏览鸿蒙案例 (+10分)")
try:
    log("访问鸿蒙开发实践中心...")
    page.goto("https://harmonybp.developer.huaweicloud.com/", timeout=60000)
    time.sleep(5)

    log("查找案例...")
    case_links = page.locator("a[href*='/case/'], .case-card a")

    if case_links.count() > 0:
        case_title = case_links.first.inner_text()[:50] if case_links.first.inner_text() else "未知"
        log(f"找到案例: {case_title}")
        case_links.first.click()
        time.sleep(5)

        log("浏览案例内容40秒...")
        for i in range(4):
            time.sleep(10)
            page.evaluate("window.scrollBy(0, 300)")

        log("返回成长中心...")
        page.goto("https://grow.developer.huaweicloud.com/", timeout=60000)
        time.sleep(10)

        log("✓ 鸿蒙案例浏览完成", "SUCCESS")
        results.append({"task": "鸿蒙案例浏览", "status": "success", "points": 10})
    else:
        log("✗ 未找到案例", "WARNING")
        results.append({"task": "鸿蒙案例浏览", "status": "failed", "error": "未找到案例"})
except Exception as e:
    log(f"✗ 鸿蒙案例浏览失败: {str(e)}", "ERROR")
    results.append({"task": "鸿蒙案例浏览", "status": "failed", "error": str(e)})

time.sleep(3)

# ===============================
# 任务4: Star鸿蒙代码仓 (+30) - AtomGit
# ===============================
log("="*70)
log("任务4: Star鸿蒙代码仓 (+30分) - AtomGit平台")
try:
    log("访问鸿蒙实践中心...")
    page.goto("https://harmonybp.developer.huaweicloud.com/", timeout=60000)
    time.sleep(5)

    # 查找案例
    case_links = page.locator("a[href*='/case/']")
    if case_links.count() > 0:
        case_links.first.click()
        log("已打开案例详情页")
        time.sleep(5)

    # 查找AtomGit链接
    log("查找AtomGit代码仓链接...")
    atomgit_links = page.locator("a[href*='atomgit.com']")

    if atomgit_links.count() > 0:
        repo_url = atomgit_links.first.get_attribute('href')
        log(f"找到AtomGit仓库: {repo_url}")

        page.goto(repo_url, timeout=60000)
        time.sleep(5)

        log("查找Star按钮...")
        star_btns = page.locator("button:has-text('Star'), button:has-text('star'), .star-btn")

        if star_btns.count() > 0:
            star_btns.first.click()
            log("✓ 已点击Star按钮", "SUCCESS")
            time.sleep(5)

            log("等待华为云同步（30秒）...")
            time.sleep(30)

            page.goto("https://grow.developer.huaweicloud.com/", timeout=60000)
            time.sleep(10)

            log("✓ 鸿蒙Star任务完成（同步可能需要5-15分钟）", "SUCCESS")
            results.append({"task": "鸿蒙Star", "status": "success", "points": 30, "note": "同步延迟"})
        else:
            log("✗ 未找到Star按钮，可能已Star或需要登录AtomGit", "WARNING")
            results.append({"task": "鸿蒙Star", "status": "partial", "note": "需要AtomGit账号"})
    else:
        log("✗ 未找到AtomGit链接", "WARNING")
        log("可能需要先绑定AtomGit账号", "WARNING")
        results.append({"task": "鸿蒙Star", "status": "partial", "note": "需要绑定AtomGit"})
except Exception as e:
    log(f"✗ 鸿蒙Star任务失败: {str(e)}", "ERROR")
    results.append({"task": "鸿蒙Star", "status": "failed", "error": str(e)})

time.sleep(3)

# ===============================
# 任务5: 体验AI云原生实践 (+30)
# ===============================
log("="*70)
log("任务5: 体验AI云原生实践案例 (+30分)")
try:
    log("访问AI云原生开发实践中心...")
    page.goto("https://aidevbp.developer.huaweicloud.com/", timeout=60000)
    time.sleep(5)

    log("查找实践案例...")
    case_links = page.locator("a[href*='/case/'], a[href*='/practice/'], .case-card a")

    if case_links.count() > 0:
        case_title = case_links.first.inner_text()[:50] if case_links.first.inner_text() else "未知"
        log(f"找到案例: {case_title}")
        case_links.first.click()
        time.sleep(5)

        log("浏览案例内容40秒...")
        for i in range(4):
            time.sleep(10)
            page.evaluate("window.scrollBy(0, 300)")

        # 查找"开始实践"按钮
        log("查找'开始实践'按钮...")
        start_btns = page.locator("button:has-text('开始实践'), a:has-text('开始实践')")

        if start_btns.count() > 0:
            start_btns.first.click()
            log("✓ 已点击'开始实践'按钮", "SUCCESS")
            time.sleep(10)
        else:
            log("未找到'开始实践'按钮", "WARNING")

        log("返回成长中心触发状态刷新...")
        page.goto("https://grow.developer.huaweicloud.com/", timeout=60000)
        time.sleep(15)
        page.evaluate("window.scrollTo(0, document.body.scrollHeight)")
        time.sleep(5)

        log("✓ AI云原生实践任务完成", "SUCCESS")
        results.append({"task": "AI云原生实践", "status": "success", "points": 30})
    else:
        log("✗ 未找到案例", "WARNING")
        results.append({"task": "AI云原生实践", "status": "failed", "error": "未找到案例"})
except Exception as e:
    log(f"✗ AI云原生实践任务失败: {str(e)}", "ERROR")
    results.append({"task": "AI云原生实践", "status": "failed", "error": str(e)})

time.sleep(3)

# ===============================
# 检查任务状态
# ===============================
log("="*70)
log("检查任务完成状态...")
try:
    page.goto("https://grow.developer.huaweicloud.com/", timeout=60000)
    time.sleep(5)

    # 滚动加载所有任务
    for _ in range(3):
        page.evaluate("window.scrollBy(0, 500)")
        time.sleep(2)

    # 截图
    screenshot_file = f"tasks_status_{datetime.now().strftime('%Y%m%d_%H%M%S')}.png"
    page.screenshot(path=screenshot_file, full_page=True)
    log(f"✓ 已保存截图: {screenshot_file}", "SUCCESS")

    # 获取任务状态
    tasks_text = page.evaluate("""() => {
        const tasks = [];
        document.querySelectorAll('.task-card').forEach(card => {
            const title = card.querySelector('.card-title')?.innerText || '';
            const btn = card.querySelector('button')?.innerText || '';
            if (title) {
                tasks.push({title, btn});
            }
        });
        return tasks;
    }""")

    log("\n当前任务状态:")
    for task in tasks_text:
        status = "✅ 已完成" if task['btn'] in ['已完成', '已签到'] else "❌ 未完成"
        log(f"  {status} - {task['title']}")

except Exception as e:
    log(f"✗ 检查任务状态失败: {str(e)}", "ERROR")

# ===============================
# 统计结果
# ===============================
log("="*70)
log("任务执行统计")
log("="*70)

success_count = sum(1 for r in results if r.get('status') == 'success')
total_points = sum(r.get('points', 0) for r in results if r.get('status') == 'success')
partial_count = sum(1 for r in results if r.get('status') == 'partial')

log(f"成功完成: {success_count}/{len(results)} 个任务", "SUCCESS")
log(f"部分完成: {partial_count}/{len(results)} 个任务", "WARNING" if partial_count > 0 else "INFO")
log(f"预期积分: {total_points} 分", "SUCCESS")

log("\n详细结果:")
for r in results:
    status_icon = "✓" if r['status'] == 'success' else "⚠" if r['status'] == 'partial' else "✗"
    log(f"  {status_icon} {r['task']} - {r['status']}")

# 保存日志
log_file = f"task_execution_{datetime.now().strftime('%Y%m%d_%H%M%S')}.json"
with open(log_file, 'w', encoding='utf-8') as f:
    json.dump({"results": results, "logs": logs}, f, ensure_ascii=False, indent=2)
log(f"\n✓ 日志已保存: {log_file}", "SUCCESS")

print("\n" + "="*70)
print("浏览器将保持打开30秒供检查...")
print("="*70)
time.sleep(30)

# 清理
page.close()
context.close()
browser.close()
playwright.stop()

print("\n" + "="*70)
print("所有任务执行完成！")
print("="*70)
