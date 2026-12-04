#!/usr/bin/env python3
"""
华为云任务手动完成工具
使用浏览器自动化控制Edge浏览器完成未完成的任务，并记录详细链路
"""

import time
import json
import sys
from datetime import datetime
from pathlib import Path

try:
    from playwright.sync_api import sync_playwright, TimeoutError as PlaywrightTimeout
except ImportError:
    print("错误: playwright 未安装")
    print("请运行: pip3 install playwright && python3 -m playwright install chromium")
    sys.exit(1)


class TaskLogger:
    """任务执行日志记录器"""

    def __init__(self, log_file):
        self.log_file = log_file
        self.logs = []

    def log(self, step, action, details="", status="info"):
        entry = {
            "timestamp": datetime.now().strftime("%Y-%m-%d %H:%M:%S"),
            "step": step,
            "action": action,
            "details": details,
            "status": status
        }
        self.logs.append(entry)

        # 实时打印
        print(f"[{entry['timestamp']}] [{status.upper()}] {step}: {action}")
        if details:
            print(f"  详情: {details}")

    def save(self):
        with open(self.log_file, 'w', encoding='utf-8') as f:
            json.dump(self.logs, f, ensure_ascii=False, indent=2)
        print(f"\n日志已保存到: {self.log_file}")


class HuaweiCloudTaskAutomation:
    """华为云任务自动化"""

    def __init__(self, headless=False):
        self.headless = headless
        self.logger = TaskLogger(f"task_completion_log_{datetime.now().strftime('%Y%m%d_%H%M%S')}.json")
        self.playwright = None
        self.browser = None
        self.context = None
        self.page = None

    def start_browser(self):
        """启动浏览器"""
        self.logger.log("初始化", "启动浏览器")

        self.playwright = sync_playwright().start()

        # 使用 Chromium (Edge兼容)
        self.browser = self.playwright.chromium.launch(
            headless=self.headless,
            args=[
                '--disable-blink-features=AutomationControlled',
                '--no-sandbox',
            ]
        )

        # 创建浏览器上下文（模拟真实用户）
        self.context = self.browser.new_context(
            viewport={'width': 1920, 'height': 1080},
            user_agent='Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36 Edg/120.0.0.0',
            locale='zh-CN',
            timezone_id='Asia/Shanghai'
        )

        self.page = self.context.new_page()
        self.logger.log("初始化", "浏览器启动成功", status="success")

    def login_huaweicloud(self):
        """登录华为云（如果需要）"""
        self.logger.log("登录", "访问华为云成长中心")

        try:
            self.page.goto("https://developer.huaweicloud.com/grow/task", timeout=60000)
            time.sleep(5)

            # 检查是否需要登录
            if "login" in self.page.url.lower():
                self.logger.log("登录", "需要登录，请手动完成登录", status="warning")
                print("\n==================================================")
                print("请在浏览器中手动登录华为云账号")
                print("登录完成后，按回车键继续...")
                print("==================================================\n")
                input()
                self.logger.log("登录", "用户已确认登录完成")
            else:
                self.logger.log("登录", "已登录状态", status="success")

        except Exception as e:
            self.logger.log("登录", f"访问失败: {str(e)}", status="error")
            raise

    def task1_star_harmony_repo(self):
        """任务1: Star一个鸿蒙案例代码仓 (+30)"""
        self.logger.log("任务1", "开始执行: Star鸿蒙案例代码仓")

        try:
            # 1. 访问鸿蒙实践中心
            self.logger.log("任务1-步骤1", "访问鸿蒙实践中心")
            self.page.goto("https://hmsc.developer.huaweicloud.com/", timeout=60000)
            time.sleep(5)

            # 2. 查找案例列表
            self.logger.log("任务1-步骤2", "查找案例列表")

            # 3. 点击第一个案例
            case_found = False
            try:
                # 尝试多种选择器
                selectors = [
                    'a[href*="/case/"]',
                    '.case-card a',
                    '.case-item a',
                ]

                for selector in selectors:
                    if self.page.locator(selector).count() > 0:
                        case_link = self.page.locator(selector).first
                        case_text = case_link.inner_text()[:50]
                        self.logger.log("任务1-步骤3", f"找到案例: {case_text}")
                        case_link.click()
                        case_found = True
                        break

            except Exception as e:
                self.logger.log("任务1-步骤3", f"点击案例失败: {str(e)}", status="error")

            if not case_found:
                self.logger.log("任务1", "未找到案例，尝试手动操作", status="warning")
                print("\n请手动点击一个案例，然后按回车继续...")
                input()

            time.sleep(5)

            # 4. 查找并点击代码仓库链接
            self.logger.log("任务1-步骤4", "查找GitCode仓库链接")

            try:
                # 查找包含gitcode的链接
                gitcode_links = self.page.locator('a[href*="gitcode.com"]')
                if gitcode_links.count() > 0:
                    gitcode_url = gitcode_links.first.get_attribute('href')
                    self.logger.log("任务1-步骤5", f"找到仓库: {gitcode_url}")

                    # 访问GitCode仓库
                    self.page.goto(gitcode_url, timeout=60000)
                    time.sleep(5)

                    # 5. 点击Star按钮
                    self.logger.log("任务1-步骤6", "查找Star按钮")

                    star_selectors = [
                        'button:has-text("Star")',
                        '.star-btn',
                        '[data-action="star"]',
                    ]

                    starred = False
                    for selector in star_selectors:
                        try:
                            if self.page.locator(selector).count() > 0:
                                self.page.locator(selector).first.click()
                                self.logger.log("任务1-步骤7", "已点击Star按钮", status="success")
                                starred = True
                                time.sleep(3)
                                break
                        except:
                            continue

                    if not starred:
                        self.logger.log("任务1", "未能自动点击Star，请手动操作", status="warning")
                        print("\n请手动点击Star按钮，然后按回车继续...")
                        input()

                    # 6. 等待同步
                    self.logger.log("任务1-步骤8", "等待华为云同步（30秒）")
                    time.sleep(30)

                    # 7. 访问成长中心触发刷新
                    self.logger.log("任务1-步骤9", "访问成长中心触发状态刷新")
                    self.page.goto("https://developer.huaweicloud.com/grow/task", timeout=60000)
                    time.sleep(10)

                    self.logger.log("任务1", "任务执行完成", status="success")

                else:
                    self.logger.log("任务1", "未找到GitCode链接", status="error")

            except Exception as e:
                self.logger.log("任务1", f"执行失败: {str(e)}", status="error")

        except Exception as e:
            self.logger.log("任务1", f"任务失败: {str(e)}", status="error")

    def task2_aidev_case_view(self):
        """任务2: 体验AI云原生实践案例 (+30)"""
        self.logger.log("任务2", "开始执行: 体验AI云原生实践案例")

        try:
            # 1. 访问AI云原生实践中心
            self.logger.log("任务2-步骤1", "访问AI云原生实践中心")
            self.page.goto("https://aidevbp.developer.huaweicloud.com/", timeout=60000)
            time.sleep(8)

            current_url = self.page.url
            self.logger.log("任务2-步骤2", f"当前页面: {current_url}")

            # 2. 查找并点击一个具体案例
            self.logger.log("任务2-步骤3", "查找案例列表")

            # 尝试用JavaScript查找案例
            case_info = self.page.evaluate("""() => {
                // 查找案例链接
                const selectors = [
                    'a[href*="/case/"]',
                    'a[href*="/practice/"]',
                    '.case-card a',
                    '.practice-item a',
                ];

                for (const sel of selectors) {
                    const links = document.querySelectorAll(sel);
                    for (const link of links) {
                        const text = (link.innerText || '').trim();
                        const href = link.href || '';
                        if (href.includes('/case/') || href.includes('/practice/')) {
                            link.scrollIntoView({block: 'center'});
                            link.click();
                            return {clicked: true, text: text.slice(0, 50), url: href};
                        }
                    }
                }

                // 如果没找到，尝试文本匹配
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
            }""")

            if case_info.get('clicked'):
                self.logger.log("任务2-步骤4", f"已点击案例: {case_info.get('text', '')}", status="success")
                time.sleep(8)
            else:
                self.logger.log("任务2-步骤4", "未能自动点击案例，尝试手动", status="warning")
                print("\n请手动点击一个具体的案例（进入详情页），然后按回车继续...")
                input()

            # 3. 在案例详情页停留并模拟浏览
            current_url = self.page.url
            self.logger.log("任务2-步骤5", f"案例详情页: {current_url}")

            self.logger.log("任务2-步骤6", "模拟真实浏览行为（90秒）")

            # 分6段，每段15秒，每段滚动一次
            for i in range(6):
                time.sleep(15)
                # 滚动页面
                self.page.evaluate("""() => {
                    window.scrollBy({
                        top: 300 + Math.random() * 200,
                        behavior: 'smooth'
                    });
                }""")
                self.logger.log("任务2-步骤6", f"浏览进度: {(i+1)*15}/90 秒")

            # 4. 访问成长中心触发刷新
            self.logger.log("任务2-步骤7", "访问成长中心触发状态刷新")
            self.page.goto("https://developer.huaweicloud.com/grow/task", timeout=60000)
            time.sleep(15)

            # 滚动页面确保所有任务都加载
            self.page.evaluate("""() => {
                window.scrollTo({
                    top: document.body.scrollHeight,
                    behavior: 'smooth'
                });
            }""")
            time.sleep(5)

            self.logger.log("任务2", "任务执行完成", status="success")

        except Exception as e:
            self.logger.log("任务2", f"任务失败: {str(e)}", status="error")

    def task3_harmony_weekly_practice(self):
        """任务3: 每周实践一次鸿蒙案例 (+100)"""
        self.logger.log("任务3", "开始执行: 鸿蒙每周实践")

        print("\n==================================================")
        print("注意: 这个任务需要创建DevSpace环境，可能需要15-30分钟")
        print("是否继续? (y/n)")
        print("==================================================\n")

        if input().lower() != 'y':
            self.logger.log("任务3", "用户取消执行", status="warning")
            return

        try:
            # 1. 访问鸿蒙实践中心
            self.logger.log("任务3-步骤1", "访问鸿蒙实践中心")
            self.page.goto("https://hmsc.developer.huaweicloud.com/", timeout=60000)
            time.sleep(5)

            # 2. 选择一个案例
            self.logger.log("任务3-步骤2", "请手动点击一个案例，然后点击'云端实践'按钮")
            print("\n请在浏览器中:")
            print("1. 点击一个案例")
            print("2. 点击'云端实践'按钮")
            print("3. 在弹窗中点击'同意'授权")
            print("完成后按回车继续...")
            input()

            # 等待环境创建
            self.logger.log("任务3-步骤3", "等待DevSpace环境创建（最多15分钟）")

            deadline = time.time() + 15 * 60  # 15分钟
            env_ready = False

            while time.time() < deadline:
                time.sleep(10)

                # 检查页面文本
                try:
                    body_text = self.page.locator('body').inner_text()

                    if "环境准备中" in body_text:
                        self.logger.log("任务3-步骤3", "环境正在创建中...")
                        continue

                    if "剩余核时" in body_text or "当前环境运行中" in body_text:
                        self.logger.log("任务3-步骤4", "环境已就绪", status="success")
                        env_ready = True
                        break

                except:
                    continue

            if not env_ready:
                self.logger.log("任务3", "环境未在15分钟内就绪", status="error")
                return

            # 3. 等待项目编译
            self.logger.log("任务3-步骤5", "等待项目编译（最多15分钟）")
            time.sleep(20)

            compile_deadline = time.time() + 15 * 60
            compiled = False

            while time.time() < compile_deadline:
                time.sleep(15)

                try:
                    body_text = self.page.locator('body').inner_text().lower()

                    success_keywords = [
                        "编译成功", "构建成功", "任务完成",
                        "build success", "compile success",
                        "successfully", "complete"
                    ]

                    for keyword in success_keywords:
                        if keyword in body_text:
                            self.logger.log("任务3-步骤6", f"检测到成功关键词: {keyword}", status="success")
                            compiled = True
                            break

                    if compiled:
                        break

                except:
                    continue

            if compiled:
                self.logger.log("任务3", "任务执行完成", status="success")
            else:
                self.logger.log("任务3", "编译未完成，但环境已运行足够时间", status="warning")

            # 访问成长中心
            time.sleep(10)
            self.page.goto("https://developer.huaweicloud.com/grow/task", timeout=60000)
            time.sleep(10)

        except Exception as e:
            self.logger.log("任务3", f"任务失败: {str(e)}", status="error")

    def check_task_status(self):
        """检查任务完成状态"""
        self.logger.log("检查状态", "访问成长中心查看任务状态")

        try:
            self.page.goto("https://developer.huaweicloud.com/grow/task", timeout=60000)
            time.sleep(10)

            # 滚动页面加载所有任务
            self.page.evaluate("""() => {
                window.scrollTo({
                    top: document.body.scrollHeight,
                    behavior: 'smooth'
                });
            }""")
            time.sleep(5)

            # 截图保存
            screenshot_path = f"task_status_{datetime.now().strftime('%Y%m%d_%H%M%S')}.png"
            self.page.screenshot(path=screenshot_path, full_page=True)
            self.logger.log("检查状态", f"已保存截图: {screenshot_path}", status="success")

            print("\n请在浏览器中查看任务完成状态")
            print(f"截图已保存到: {screenshot_path}")

        except Exception as e:
            self.logger.log("检查状态", f"失败: {str(e)}", status="error")

    def run_all_tasks(self):
        """执行所有未完成的任务"""
        try:
            self.start_browser()
            self.login_huaweicloud()

            print("\n==================================================")
            print("请选择要执行的任务:")
            print("1. Star一个鸿蒙案例代码仓 (+30)")
            print("2. 体验AI云原生实践案例 (+30)")
            print("3. 每周实践一次鸿蒙案例 (+100)")
            print("4. 检查任务状态")
            print("5. 执行全部任务 (1+2)")
            print("0. 退出")
            print("==================================================\n")

            choice = input("请输入选项 (0-5): ").strip()

            if choice == '1':
                self.task1_star_harmony_repo()
                self.check_task_status()
            elif choice == '2':
                self.task2_aidev_case_view()
                self.check_task_status()
            elif choice == '3':
                self.task3_harmony_weekly_practice()
                self.check_task_status()
            elif choice == '4':
                self.check_task_status()
            elif choice == '5':
                self.task1_star_harmony_repo()
                time.sleep(5)
                self.task2_aidev_case_view()
                self.check_task_status()
            elif choice == '0':
                print("退出")
            else:
                print("无效选项")

            print("\n任务执行完成，浏览器将保持打开30秒供检查...")
            time.sleep(30)

        except KeyboardInterrupt:
            self.logger.log("执行", "用户中断", status="warning")
        except Exception as e:
            self.logger.log("执行", f"出错: {str(e)}", status="error")
        finally:
            self.cleanup()

    def cleanup(self):
        """清理资源"""
        self.logger.log("清理", "关闭浏览器")

        if self.page:
            self.page.close()
        if self.context:
            self.context.close()
        if self.browser:
            self.browser.close()
        if self.playwright:
            self.playwright.stop()

        self.logger.save()
        print("\n所有任务执行记录已保存")


def main():
    print("""
╔══════════════════════════════════════════════════════════╗
║        华为云任务手动完成工具                              ║
║        自动化控制浏览器完成未完成的任务                     ║
╚══════════════════════════════════════════════════════════╝
    """)

    automation = HuaweiCloudTaskAutomation(headless=False)
    automation.run_all_tasks()


if __name__ == "__main__":
    main()
