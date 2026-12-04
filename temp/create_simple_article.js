const { Document, Packer, Paragraph, TextRun, HeadingLevel, AlignmentType, PageBreak } = require('docx');
const fs = require('fs');

const doc = new Document({
    creator: "hwcloud-automation",
    title: "华为云积分自动化工具",

    styles: {
        default: {
            document: {
                run: { font: "Microsoft YaHei", size: 24 },
                paragraph: { spacing: { line: 360, before: 100, after: 100 } }
            },
            heading1: {
                run: { font: "Microsoft YaHei", size: 36, bold: true, color: "2E75B6" },
                paragraph: { spacing: { before: 480, after: 240 }, keepNext: true }
            },
            heading2: {
                run: { font: "Microsoft YaHei", size: 28, bold: true, color: "5B9BD5" },
                paragraph: { spacing: { before: 360, after: 180 }, keepNext: true }
            }
        }
    },

    sections: [{
        properties: {
            page: { size: { width: 12240, height: 15840 }, margin: { top: 1440, right: 1440, bottom: 1440, left: 1440 } }
        },
        children: [
            // 标题
            new Paragraph({
                alignment: AlignmentType.CENTER,
                spacing: { before: 1440, after: 720 },
                children: [
                    new TextRun({
                        text: "华为云积分自动化工具",
                        font: "Microsoft YaHei",
                        size: 56,
                        bold: true,
                        color: "2E75B6"
                    })
                ]
            }),

            new Paragraph({
                alignment: AlignmentType.CENTER,
                spacing: { after: 1440 },
                children: [
                    new TextRun({
                        text: "一键部署，每月自动获取2000+积分",
                        font: "Microsoft YaHei",
                        size: 24,
                        italics: true,
                        color: "7F7F7F"
                    })
                ]
            }),

            // 这是什么
            new Paragraph({
                text: "这是什么？",
                heading: HeadingLevel.HEADING_1
            }),

            new Paragraph({
                text: "华为云开发者成长中心任务自动化工具。每天自动签到、做任务、拿积分。"
            }),

            new Paragraph({
                text: "• 单账号每月稳定获得 2000+ 积分",
                bullet: { level: 0 },
                spacing: { before: 240 }
            }),
            new Paragraph({
                text: "• 支持多账号管理",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• Web界面可视化管理",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 一键部署，5分钟搞定",
                bullet: { level: 0 }
            }),

            // 界面截图
            new Paragraph({
                text: "界面展示",
                heading: HeadingLevel.HEADING_1
            }),

            new Paragraph({
                text: "[截图1：控制台主界面]",
                alignment: AlignmentType.CENTER,
                spacing: { before: 240, after: 120 },
                italics: true,
                color: "7F7F7F"
            }),

            new Paragraph({
                text: "打开浏览器访问 http://你的服务器IP:8899，或者打开 demo_interface.html 截图",
                alignment: AlignmentType.CENTER,
                spacing: { after: 480 },
                size: 20,
                color: "C00000"
            }),

            new Paragraph({
                text: "[截图2：账号卡片详情]",
                alignment: AlignmentType.CENTER,
                spacing: { before: 240, after: 120 },
                italics: true,
                color: "7F7F7F"
            }),

            new Paragraph({
                text: "显示实时积分、在线状态、任务按钮",
                alignment: AlignmentType.CENTER,
                spacing: { after: 480 },
                size: 20,
                color: "C00000"
            }),

            new Paragraph({
                text: "[截图3：定时任务列表]",
                alignment: AlignmentType.CENTER,
                spacing: { before: 240, after: 120 },
                italics: true,
                color: "7F7F7F"
            }),

            new Paragraph({
                text: "每日/每周/每月任务自动执行",
                alignment: AlignmentType.CENTER,
                spacing: { after: 480 },
                size: 20,
                color: "C00000"
            }),

            new Paragraph({ children: [new PageBreak()] }),

            // 能做什么
            new Paragraph({
                text: "能做什么？",
                heading: HeadingLevel.HEADING_1
            }),

            new Paragraph({
                text: "每日任务（65积分/天）",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({ text: "• 每日签到 +10分", bullet: { level: 0 } }),
            new Paragraph({ text: "• 体验AI DevSpace +20分", bullet: { level: 0 } }),
            new Paragraph({ text: "• 浏览鸿蒙案例 +15分", bullet: { level: 0 } }),
            new Paragraph({ text: "• Star代码仓 +20分", bullet: { level: 0 } }),

            new Paragraph({
                text: "每周任务（190积分/周）",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({ text: "• 云实验 +60分", bullet: { level: 0 } }),
            new Paragraph({ text: "• 提Issue +60分", bullet: { level: 0 } }),
            new Paragraph({ text: "• Star仓库 +40分", bullet: { level: 0 } }),
            new Paragraph({ text: "• 开发者活动 +30分", bullet: { level: 0 } }),

            new Paragraph({
                text: "每月任务（100积分/月）",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({ text: "• 展览馆发布 +100分", bullet: { level: 0 } }),

            new Paragraph({
                text: "💡 单账号每月 2000+ 积分，三个账号就是 6000+ 积分！",
                bold: true,
                color: "2E75B6",
                spacing: { before: 480 }
            }),

            new Paragraph({ children: [new PageBreak()] }),

            // 核心特性
            new Paragraph({
                text: "核心特性",
                heading: HeadingLevel.HEADING_1
            }),

            new Paragraph({
                text: "30天免验证机制",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "华为云会记住\"信任设备\"。首次验证后，30天内无需再次处理验证码，完全自动化运行。"
            }),

            new Paragraph({
                text: "• 首次添加账号：手动拖动滑块验证（30秒）",
                bullet: { level: 0 },
                spacing: { before: 240 }
            }),
            new Paragraph({
                text: "• 之后30天：完全自动化，零人工介入",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 30天后：再验证一次即可",
                bullet: { level: 0 }
            }),

            new Paragraph({
                text: "Web管理界面",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({ text: "• 账号卡片：显示积分、状态、操作按钮", bullet: { level: 0 } }),
            new Paragraph({ text: "• 定时任务：设置执行时间和账号", bullet: { level: 0 } }),
            new Paragraph({ text: "• 实时日志：查看任务执行情况", bullet: { level: 0 } }),
            new Paragraph({ text: "• 推送通知：任务完成推送到微信", bullet: { level: 0 } }),

            new Paragraph({ children: [new PageBreak()] }),

            // 一键部署
            new Paragraph({
                text: "一键部署",
                heading: HeadingLevel.HEADING_1
            }),

            new Paragraph({
                text: "系统要求",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({ text: "• Linux服务器（Ubuntu/Debian/CentOS）", bullet: { level: 0 } }),
            new Paragraph({ text: "• 2GB内存、5GB硬盘", bullet: { level: 0 } }),
            new Paragraph({ text: "• 固定公网IP", bullet: { level: 0 } }),

            new Paragraph({
                text: "安装命令",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "curl -fsSL https://raw.githubusercontent.com/qiandali1999/hwcloud-automation/main/install.sh | sudo bash",
                font: "Consolas",
                size: 20,
                spacing: { before: 240, after: 240 }
            }),

            new Paragraph({
                text: "脚本会自动安装所有依赖（Go、Python、浏览器等），5-15分钟完成。"
            }),

            new Paragraph({
                text: "使用步骤",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "1. 访问管理界面",
                bold: true,
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "http://你的服务器IP:8899",
                font: "Consolas",
                size: 20,
                spacing: { before: 120, after: 120 }
            }),

            new Paragraph({
                text: "首次访问设置管理员账号密码。",
                spacing: { after: 240 }
            }),

            new Paragraph({
                text: "2. 添加华为云账号",
                bold: true
            }),

            new Paragraph({
                text: "点击右上角\"+添加账号\"，输入手机号和密码。",
                spacing: { before: 120, after: 120 }
            }),

            new Paragraph({
                text: "如遇滑块验证码：点击\"在浏览器中打开画面\"，在VNC窗口手动拖动滑块。验证通过后自动保存，30天内无需再验证。",
                spacing: { after: 240 }
            }),

            new Paragraph({
                text: "3. 设置定时任务",
                bold: true
            }),

            new Paragraph({
                text: "切换到\"定时任务\"页面，点击\"+新增调度\"：",
                spacing: { before: 120, after: 120 }
            }),

            new Paragraph({ text: "• 任务类型：每日任务", bullet: { level: 0 } }),
            new Paragraph({ text: "• 执行时间：09:00", bullet: { level: 0 } }),
            new Paragraph({ text: "• 执行账号：选择你的账号", bullet: { level: 0 } }),
            new Paragraph({ text: "• 点击保存", bullet: { level: 0 } }),

            new Paragraph({
                text: "完成！系统会按时自动执行任务。",
                bold: true,
                spacing: { before: 240 }
            }),

            new Paragraph({ children: [new PageBreak()] }),

            // 服务管理
            new Paragraph({
                text: "服务管理",
                heading: HeadingLevel.HEADING_1
            }),

            new Paragraph({
                text: "常用命令",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "# 查看状态",
                font: "Consolas",
                size: 20,
                spacing: { before: 240, after: 0 }
            }),
            new Paragraph({
                text: "systemctl status hwcloud-console",
                font: "Consolas",
                size: 20,
                spacing: { before: 0, after: 240 }
            }),

            new Paragraph({
                text: "# 重启服务",
                font: "Consolas",
                size: 20,
                spacing: { before: 0, after: 0 }
            }),
            new Paragraph({
                text: "sudo systemctl restart hwcloud-console",
                font: "Consolas",
                size: 20,
                spacing: { before: 0, after: 240 }
            }),

            new Paragraph({
                text: "# 查看日志",
                font: "Consolas",
                size: 20,
                spacing: { before: 0, after: 0 }
            }),
            new Paragraph({
                text: "tail -f /opt/hwcloud-demo/logs/service.log",
                font: "Consolas",
                size: 20,
                spacing: { before: 0, after: 240 }
            }),

            new Paragraph({
                text: "更新程序",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "cd /opt/hwcloud-demo",
                font: "Consolas",
                size: 20,
                spacing: { before: 240, after: 0 }
            }),
            new Paragraph({
                text: "sudo bash update.sh",
                font: "Consolas",
                size: 20,
                spacing: { before: 0, after: 240 }
            }),

            new Paragraph({ children: [new PageBreak()] }),

            // 实际效果
            new Paragraph({
                text: "实际效果",
                heading: HeadingLevel.HEADING_1
            }),

            new Paragraph({
                text: "积分收益（单账号/月）",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({ text: "• 每日任务：65分 × 30天 = 1950分", bullet: { level: 0 } }),
            new Paragraph({ text: "• 每周任务：190分 × 4周 = 760分", bullet: { level: 0 } }),
            new Paragraph({ text: "• 每月任务：100分", bullet: { level: 0 } }),
            new Paragraph({
                text: "• 合计：2810分/月",
                bullet: { level: 0 },
                bold: true,
                color: "2E75B6"
            }),

            new Paragraph({
                text: "日志示例",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "[2026-12-03 09:00:01] 开始执行每日任务",
                font: "Consolas",
                size: 18,
                spacing: { before: 240, after: 0 }
            }),
            new Paragraph({
                text: "[2026-12-03 09:00:05] ✓ 每日签到 +10分",
                font: "Consolas",
                size: 18,
                spacing: { before: 0, after: 0 }
            }),
            new Paragraph({
                text: "[2026-12-03 09:00:12] ✓ AI DevSpace +20分",
                font: "Consolas",
                size: 18,
                spacing: { before: 0, after: 0 }
            }),
            new Paragraph({
                text: "[2026-12-03 09:00:28] ✓ 鸿蒙案例 +15分",
                font: "Consolas",
                size: 18,
                spacing: { before: 0, after: 0 }
            }),
            new Paragraph({
                text: "[2026-12-03 09:00:45] ✓ Star代码仓 +20分",
                font: "Consolas",
                size: 18,
                spacing: { before: 0, after: 0 }
            }),
            new Paragraph({
                text: "[2026-12-03 09:00:46] 任务完成，共获得 65分",
                font: "Consolas",
                size: 18,
                spacing: { before: 0, after: 240 }
            }),

            new Paragraph({
                text: "全程45秒，完全自动化。",
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "资源占用",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({ text: "• 内存：常驻约7MB", bullet: { level: 0 } }),
            new Paragraph({ text: "• CPU：闲时几乎0%，执行时10%左右", bullet: { level: 0 } }),
            new Paragraph({ text: "• 磁盘：约2GB（含浏览器）", bullet: { level: 0 } }),

            new Paragraph({ children: [new PageBreak()] }),

            // 项目地址
            new Paragraph({
                text: "项目地址",
                heading: HeadingLevel.HEADING_1
            }),

            new Paragraph({
                text: "GitHub：https://github.com/qiandali1999/hwcloud-automation",
                font: "Consolas",
                size: 22,
                spacing: { before: 240, after: 480 }
            }),

            new Paragraph({
                text: "• 完全开源，代码可审查",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 一键安装脚本：install.sh",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 更新脚本：update.sh",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 卸载脚本：uninstall.sh",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 完整文档：INSTALL.md",
                bullet: { level: 0 }
            }),

            new Paragraph({
                text: "使用提醒",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({ text: "• 仅供个人学习使用", bullet: { level: 0 } }),
            new Paragraph({ text: "• 遵守华为云服务条款", bullet: { level: 0 } }),
            new Paragraph({ text: "• 保护好账号密码", bullet: { level: 0 } }),
            new Paragraph({ text: "• 合理使用，不要频繁请求", bullet: { level: 0 } }),

            // 结尾
            new Paragraph({
                text: "━━━━━━━━━━━━━━━━━━━━━━",
                alignment: AlignmentType.CENTER,
                spacing: { before: 720, after: 240 }
            }),

            new Paragraph({
                alignment: AlignmentType.CENTER,
                children: [
                    new TextRun({
                        text: "开始使用",
                        bold: true,
                        size: 32,
                        color: "2E75B6"
                    })
                ]
            }),

            new Paragraph({
                alignment: AlignmentType.CENTER,
                spacing: { before: 240 },
                children: [
                    new TextRun({
                        text: "复制安装命令，5分钟部署完成 🚀",
                        size: 24
                    })
                ]
            }),

            new Paragraph({
                text: "━━━━━━━━━━━━━━━━━━━━━━",
                alignment: AlignmentType.CENTER,
                spacing: { before: 240 }
            })
        ]
    }]
});

Packer.toBuffer(doc).then(buffer => {
    fs.writeFileSync("hwcloud-simple.docx", buffer);
    console.log("✓ 简洁版文章创建成功: hwcloud-simple.docx");
});
