#!/usr/bin/env python3
"""
华为云成长中心任务自动完成工具 v2.0
支持2024年最新任务清单
"""

import time
import json
from datetime import datetime
from playwright.sync_api import sync_playwright

class HuaweiGrowthCenterBot:
    def __init__(self):
        self.playwright = None
        self.browser = None
        self.context = None
        self.page = None
        self.logs = []

    def log(self, message, level="INFO"):
        """记录日志"""
        timestamp = datetime.now().strftime("%Y-%m-%d %H:%M:%S")
        log_entry = {
            "timestamp": timestamp,
            "level": level,
            "message": message
        }
        self.logs.append(log_entry)
        print(f"[{timestamp}] [{level}] {message}")

    def start_browser(self):
        """启动浏览器"""
        self.log("启动浏览器...")
        self.playwright = sync_playwright().start()
        self.browser = self.playwright.chromium.launch(
            headless=False,
            args=['--disable-blink-features=AutomationControlled']
        )
        self.context = self.browser.new_context(
            viewport={'width': 1920, 'height': 1080},
            user_agent='Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36'
        )
        self.page = self.context.new_page()
        self.log("浏览器启动成功", "SUCCESS")

    def login_check(self):
        """检查登录状态"""
        self.log("访问华为云成长中心...")
        self.page.goto("https://grow.developer.huaweicloud.com/", timeout=60000)
        time.sleep(5)

        if "login" in self.page.url.lower():
            self.log("需要登录，请手动完成登录", "WARNING")
            print("\n" + "="*70)
            print("请在浏览器中手动登录华为云账号")
            print("登录完成后，按回车键继续...")
            print("="*70 + "\n")
            input()
            self.page.goto("https://grow.developer.huaweicloud.com/", timeout=60000)
            time.sleep(3)

        self.log("已登录，继续执行任务", "SUCCESS")

    def task_daily_signin(self):
        """任务1: 每日签到 (+10)"""
        self.log("="*70)
        self.log("开始任务: 每日签到 (+10分)")

        try:
            # 查找签到按钮
            signin_btn = self.page.locator("button:has-text('签到')")

            if signin_btn.count() > 0 and signin_btn.first.is_visible():
                signin_btn.first.click()
                self.log("已点击签到按钮", "SUCCESS")
                time.sleep(3)
            else:
                self.log("签到按钮不可见，可能今日已签到", "INFO")

            self.log("每日签到任务完成", "SUCCESS")
            return {"task": "每日签到", "status": "success", "points": 10}

        except Exception as e:
            self.log(f"每日签到失败: {str(e)}", "ERROR")
            return {"task": "每日签到", "status": "failed", "error": str(e)}

    def task_ai_devspace(self):
        """任务2: 体验AI DevSpace (+30)"""
        self.log("="*70)
        self.log("开始任务: 体验AI DevSpace (+30分)")

        try:
            # 访问AI Agent开发实践中心
            self.log("访问AI Agent开发实践中心...")
            self.page.goto("https://hands-on-agent.developer.huaweicloud.com/", timeout=60000)
            time.sleep(5)

            # 查找AI DevSpace入口
            self.log("查找AI DevSpace...")
            devspace_links = self.page.locator("a:has-text('DevSpace'), a:has-text('体验'), button:has-text('体验')")

            if devspace_links.count() > 0:
                devspace_links.first.click()
                self.log("已点击DevSpace链接", "SUCCESS")
                time.sleep(10)

            # 停留60秒
            self.log("在页面停留60秒...")
            time.sleep(60)

            # 返回成长中心触发刷新
            self.log("返回成长中心触发状态刷新...")
            self.page.goto("https://grow.developer.huaweicloud.com/", timeout=60000)
            time.sleep(10)

            self.log("AI DevSpace任务完成", "SUCCESS")
            return {"task": "AI DevSpace", "status": "success", "points": 30}

        except Exception as e:
            self.log(f"AI DevSpace任务失败: {str(e)}", "ERROR")
            return {"task": "AI DevSpace", "status": "failed", "error": str(e)}

    def task_harmony_browse(self):
        """任务3: 每日浏览一个鸿蒙案例 (+10)"""
        self.log("="*70)
        self.log("开始任务: 每日浏览一个鸿蒙案例 (+10分)")

        try:
            # 访问鸿蒙实践中心
            self.log("访问鸿蒙开发实践中心...")
            self.page.goto("https://harmonybp.developer.huaweicloud.com/", timeout=60000)
            time.sleep(5)

            # 查找案例链接
            self.log("查找案例...")
            case_links = self.page.locator("a[href*='/case/'], .case-card a, .practice-item a")

            if case_links.count() > 0:
                case_link = case_links.first
                case_title = case_link.inner_text()[:50] if case_link.inner_text() else "未知案例"
                self.log(f"找到案例: {case_title}")

                case_link.click()
                self.log("已打开案例详情页", "SUCCESS")
                time.sleep(5)

                # 停留40秒并滚动
                self.log("浏览案例内容40秒...")
                for i in range(4):
                    time.sleep(10)
                    self.page.evaluate("window.scrollBy(0, 300)")

                # 返回成长中心
                self.log("返回成长中心触发状态刷新...")
                self.page.goto("https://grow.developer.huaweicloud.com/", timeout=60000)
                time.sleep(10)

                self.log("鸿蒙案例浏览任务完成", "SUCCESS")
                return {"task": "鸿蒙案例浏览", "status": "success", "points": 10}
            else:
                self.log("未找到案例链接", "WARNING")
                return {"task": "鸿蒙案例浏览", "status": "failed", "error": "未找到案例"}

        except Exception as e:
            self.log(f"鸿蒙案例浏览失败: {str(e)}", "ERROR")
            return {"task": "鸿蒙案例浏览", "status": "failed", "error": str(e)}

    def task_harmony_star(self):
        """任务4: Star一个鸿蒙案例代码仓 (+30) - AtomGit"""
        self.log("="*70)
        self.log("开始任务: Star一个鸿蒙案例代码仓 (+30分)")
        self.log("注意: 华为云已从GitCode迁移到AtomGit", "WARNING")

        try:
            # 访问鸿蒙实践中心
            self.log("访问鸿蒙开发实践中心...")
            self.page.goto("https://harmonybp.developer.huaweicloud.com/", timeout=60000)
            time.sleep(5)

            # 查找案例
            case_links = self.page.locator("a[href*='/case/']").first
            if case_links.count() > 0:
                case_links.click()
                self.log("已打开案例详情页")
                time.sleep(5)

            # 查找AtomGit链接
            self.log("查找AtomGit代码仓链接...")
            atomgit_links = self.page.locator("a[href*='atomgit.com']")

            if atomgit_links.count() > 0:
                repo_url = atomgit_links.first.get_attribute('href')
                self.log(f"找到AtomGit仓库: {repo_url}")

                # 访问AtomGit
                self.page.goto(repo_url, timeout=60000)
                time.sleep(5)

                # 查找Star按钮
                self.log("查找Star按钮...")
                star_btns = self.page.locator("button:has-text('Star'), button:has-text('star'), .star-btn")

                if star_btns.count() > 0:
                    star_btns.first.click()
                    self.log("已点击Star按钮", "SUCCESS")
                    time.sleep(5)

                    # 等待30秒让华为云同步
                    self.log("等待华为云同步（30秒）...")
                    time.sleep(30)

                    # 返回成长中心
                    self.page.goto("https://grow.developer.huaweicloud.com/", timeout=60000)
                    time.sleep(10)

                    self.log("鸿蒙Star任务完成（同步可能需要5-15分钟）", "SUCCESS")
                    return {"task": "鸿蒙Star", "status": "success", "points": 30, "note": "同步延迟"}
                else:
                    self.log("未找到Star按钮，可能已Star或需要登录AtomGit", "WARNING")

            else:
                self.log("未找到AtomGit链接", "WARNING")
                self.log("可能需要先绑定AtomGit账号", "WARNING")

            return {"task": "鸿蒙Star", "status": "partial", "points": 0, "note": "需要AtomGit账号"}

        except Exception as e:
            self.log(f"鸿蒙Star任务失败: {str(e)}", "ERROR")
            return {"task": "鸿蒙Star", "status": "failed", "error": str(e)}

    def task_aidev_practice(self):
        """任务5: 体验AI云原生实践案例 (+30) - 新增"开始实践"要求"""
        self.log("="*70)
        self.log("开始任务: 体验AI云原生实践案例 (+30分)")
        self.log("注意: 需要点击'开始实践'按钮", "WARNING")

        try:
            # 访问AI云原生实践中心
            self.log("访问AI云原生开发实践中心...")
            self.page.goto("https://aidevbp.developer.huaweicloud.com/", timeout=60000)
            time.sleep(5)

            # 查找实践案例
            self.log("查找实践案例...")
            case_links = self.page.locator("a[href*='/case/'], a[href*='/practice/'], .case-card a")

            if case_links.count() > 0:
                case_link = case_links.first
                case_title = case_link.inner_text()[:50] if case_link.inner_text() else "未知案例"
                self.log(f"找到案例: {case_title}")

                case_link.click()
                self.log("已打开案例详情页", "SUCCESS")
                time.sleep(5)

                # 浏览内容40秒
                self.log("浏览案例内容40秒...")
                for i in range(4):
                    time.sleep(10)
                    self.page.evaluate("window.scrollBy(0, 300)")

                # 查找并点击"开始实践"按钮 ⭐ 新增要求
                self.log("查找'开始实践'按钮...")
                start_btns = self.page.locator("button:has-text('开始实践'), a:has-text('开始实践'), .start-practice")

                if start_btns.count() > 0:
                    start_btns.first.click()
                    self.log("已点击'开始实践'按钮", "SUCCESS")
                    time.sleep(10)  # 等待实践环境加载
                else:
                    self.log("未找到'开始实践'按钮，可能页面结构有变化", "WARNING")

                # 返回成长中心
                self.log("返回成长中心触发状态刷新...")
                self.page.goto("https://grow.developer.huaweicloud.com/", timeout=60000)
                time.sleep(15)
                self.page.evaluate("window.scrollTo(0, document.body.scrollHeight)")
                time.sleep(5)

                self.log("AI云原生实践任务完成", "SUCCESS")
                return {"task": "AI云原生实践", "status": "success", "points": 30}
            else:
                self.log("未找到案例", "WARNING")
                return {"task": "AI云原生实践", "status": "failed", "error": "未找到案例"}

        except Exception as e:
            self.log(f"AI云原生实践任务失败: {str(e)}", "ERROR")
            return {"task": "AI云原生实践", "status": "failed", "error": str(e)}

    def check_tasks_status(self):
        """检查任务完成状态"""
        self.log("="*70)
        self.log("检查任务完成状态...")

        try:
            self.page.goto("https://grow.developer.huaweicloud.com/", timeout=60000)
            time.sleep(5)

            # 滚动加载所有任务
            for _ in range(3):
                self.page.evaluate("window.scrollBy(0, 500)")
                time.sleep(2)

            # 截图保存
            screenshot_file = f"tasks_status_{datetime.now().strftime('%Y%m%d_%H%M%S')}.png"
            self.page.screenshot(path=screenshot_file, full_page=True)
            self.log(f"已保存截图: {screenshot_file}", "SUCCESS")

            # 获取任务状态
            tasks_text = self.page.evaluate("""() => {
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

            self.log("\n当前任务状态:")
            for task in tasks_text:
                status = "✅ 已完成" if task['btn'] in ['已完成', '已签到'] else "❌ 未完成"
                self.log(f"  {status} - {task['title']}")

            return {"tasks": tasks_text, "screenshot": screenshot_file}

        except Exception as e:
            self.log(f"检查任务状态失败: {str(e)}", "ERROR")
            return {"error": str(e)}

    def run_daily_tasks(self):
        """执行所有每日任务"""
        self.log("\n" + "="*70)
        self.log("开始执行每日任务...")
        self.log("="*70)

        results = []

        # 1. 每日签到
        results.append(self.task_daily_signin())
        time.sleep(3)

        # 2. AI DevSpace
        results.append(self.task_ai_devspace())
        time.sleep(3)

        # 3. 鸿蒙浏览
        results.append(self.task_harmony_browse())
        time.sleep(3)

        # 4. 鸿蒙Star (AtomGit)
        results.append(self.task_harmony_star())
        time.sleep(3)

        # 5. AI云原生实践
        results.append(self.task_aidev_practice())
        time.sleep(3)

        # 检查状态
        status = self.check_tasks_status()

        return {"tasks": results, "status": status}

    def save_logs(self):
        """保存日志"""
        log_file = f"task_execution_{datetime.now().strftime('%Y%m%d_%H%M%S')}.json"
        with open(log_file, 'w', encoding='utf-8') as f:
            json.dump(self.logs, f, ensure_ascii=False, indent=2)
        print(f"\n日志已保存: {log_file}")

    def cleanup(self):
        """清理资源"""
        if self.page:
            self.page.close()
        if self.context:
            self.context.close()
        if self.browser:
            self.browser.close()
        if self.playwright:
            self.playwright.stop()

    def run(self):
        """主执行流程"""
        try:
            self.start_browser()
            self.login_check()

            print("\n" + "="*70)
            print("请选择要执行的任务:")
            print("1. 执行所有每日任务 (推荐)")
            print("2. 只检查任务状态")
            print("3. 单独执行某个任务")
            print("="*70)

            choice = input("请输入选项 (1-3): ").strip()

            if choice == '1':
                results = self.run_daily_tasks()

                # 统计结果
                success_count = sum(1 for r in results['tasks'] if r.get('status') == 'success')
                total_points = sum(r.get('points', 0) for r in results['tasks'] if r.get('status') == 'success')

                print("\n" + "="*70)
                print(f"任务执行完成！")
                print(f"成功: {success_count}/{len(results['tasks'])} 个任务")
                print(f"预期积分: {total_points} 分")
                print("="*70)

            elif choice == '2':
                self.check_tasks_status()

            elif choice == '3':
                print("\n可用任务:")
                print("1. 每日签到 (+10)")
                print("2. AI DevSpace (+30)")
                print("3. 鸿蒙浏览 (+10)")
                print("4. 鸿蒙Star (+30)")
                print("5. AI云原生 (+30)")

                task_choice = input("选择任务 (1-5): ").strip()

                if task_choice == '1':
                    self.task_daily_signin()
                elif task_choice == '2':
                    self.task_ai_devspace()
                elif task_choice == '3':
                    self.task_harmony_browse()
                elif task_choice == '4':
                    self.task_harmony_star()
                elif task_choice == '5':
                    self.task_aidev_practice()

                self.check_tasks_status()

            print("\n浏览器将保持打开30秒供检查...")
            time.sleep(30)

        except KeyboardInterrupt:
            self.log("用户中断执行", "WARNING")
        except Exception as e:
            self.log(f"执行出错: {str(e)}", "ERROR")
        finally:
            self.save_logs()
            self.cleanup()


if __name__ == "__main__":
    print("""
╔══════════════════════════════════════════════════════════════════╗
║                                                                  ║
║        华为云成长中心任务自动完成工具 v2.0                        ║
║        支持2024年最新任务（包括AtomGit迁移）                      ║
║                                                                  ║
╚══════════════════════════════════════════════════════════════════╝
    """)

    bot = HuaweiGrowthCenterBot()
    bot.run()
