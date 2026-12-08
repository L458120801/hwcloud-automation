const { Document, Packer, Paragraph, TextRun, HeadingLevel, AlignmentType,
        TableOfContents, PageBreak, Table, TableRow, TableCell, WidthType,
        BorderStyle, VerticalAlign, ShadingType, UnderlineType, TabStopType,
        TabStopPosition } = require('docx');
const fs = require('fs');

// 创建文档
const doc = new Document({
    creator: "hwcloud-automation",
    title: "华为云自动化平台：从原理到部署的完整实践",
    description: "详细介绍项目原理、部署逻辑和华为云验证机制",

    styles: {
        default: {
            document: {
                run: {
                    font: "Microsoft YaHei",
                    size: 24, // 12pt
                },
                paragraph: {
                    spacing: {
                        line: 360, // 1.5倍行距
                        before: 100,
                        after: 100,
                    }
                }
            },
            heading1: {
                run: {
                    font: "Microsoft YaHei",
                    size: 32, // 16pt
                    bold: true,
                    color: "2E75B6",
                },
                paragraph: {
                    spacing: {
                        before: 480,
                        after: 240,
                    },
                    keepNext: true,
                }
            },
            heading2: {
                run: {
                    font: "Microsoft YaHei",
                    size: 28, // 14pt
                    bold: true,
                    color: "2E75B6",
                },
                paragraph: {
                    spacing: {
                        before: 360,
                        after: 180,
                    },
                    keepNext: true,
                }
            },
            heading3: {
                run: {
                    font: "Microsoft YaHei",
                    size: 26, // 13pt
                    bold: true,
                    color: "5B9BD5",
                },
                paragraph: {
                    spacing: {
                        before: 240,
                        after: 120,
                    },
                    keepNext: true,
                }
            },
        },
    },

    sections: [{
        properties: {
            page: {
                size: {
                    width: 12240,  // US Letter width
                    height: 15840, // US Letter height
                },
                margin: {
                    top: 1440,    // 1 inch
                    right: 1440,
                    bottom: 1440,
                    left: 1440,
                },
            },
        },
        children: [
            // 封面
            new Paragraph({
                text: "华为云自动化平台",
                heading: HeadingLevel.TITLE,
                alignment: AlignmentType.CENTER,
                spacing: { before: 2880, after: 480 },
                children: [
                    new TextRun({
                        text: "华为云自动化平台",
                        font: "Microsoft YaHei",
                        size: 48,
                        bold: true,
                        color: "2E75B6",
                    }),
                ],
            }),

            new Paragraph({
                alignment: AlignmentType.CENTER,
                spacing: { after: 240 },
                children: [
                    new TextRun({
                        text: "从原理到部署的完整实践",
                        font: "Microsoft YaHei",
                        size: 32,
                        color: "5B9BD5",
                    }),
                ],
            }),

            new Paragraph({
                alignment: AlignmentType.CENTER,
                spacing: { before: 1440, after: 240 },
                children: [
                    new TextRun({
                        text: "技术深度解析 · 一键部署实战 · 验证机制破解",
                        font: "Microsoft YaHei",
                        size: 24,
                        italics: true,
                    }),
                ],
            }),

            new Paragraph({
                alignment: AlignmentType.CENTER,
                spacing: { before: 2880 },
                children: [
                    new TextRun({
                        text: "版本：v2.0.0",
                        font: "Microsoft YaHei",
                        size: 20,
                    }),
                ],
            }),

            new Paragraph({
                alignment: AlignmentType.CENTER,
                children: [
                    new TextRun({
                        text: "更新时间：2026-12-03",
                        font: "Microsoft YaHei",
                        size: 20,
                    }),
                ],
            }),

            new Paragraph({
                alignment: AlignmentType.CENTER,
                spacing: { before: 480 },
                children: [
                    new TextRun({
                        text: "GitHub: https://github.com/qiandali1999/hwcloud-automation",
                        font: "Microsoft YaHei",
                        size: 18,
                        color: "0563C1",
                        underline: { type: UnderlineType.SINGLE },
                    }),
                ],
            }),

            // 分页
            new Paragraph({
                children: [new PageBreak()],
            }),

            // 目录
            new Paragraph({
                text: "目录",
                heading: HeadingLevel.HEADING_1,
            }),

            new TableOfContents("目录", {
                hyperlink: true,
                headingStyleRange: "1-3",
            }),

            new Paragraph({
                children: [new PageBreak()],
            }),

            // 第一章：项目背景
            new Paragraph({
                text: "第一章  项目背景与目标",
                heading: HeadingLevel.HEADING_1,
            }),

            new Paragraph({
                text: "1.1 为什么需要自动化",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "华为云开发者成长中心提供了丰富的积分任务系统，开发者可以通过完成各类任务获取积分，兑换云资源和权益。然而，这些任务具有以下特点：",
            }),

            new Paragraph({
                text: "• 重复性高：每日签到、浏览案例等任务需要每天重复执行",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 操作繁琐：需要手动登录、点击、等待页面加载",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 时间固定：某些任务需要在特定时间段完成",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 多账号管理困难：团队或个人拥有多个账号时，管理成本高",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "作为技术人员，我们希望将这些重复性工作自动化，把时间投入到真正的技术学习和创新中。",
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "1.2 项目目标",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "本项目旨在打造一个完整的华为云账号管理与自动化任务平台，实现：",
            }),

            new Paragraph({
                text: "✓ 多账号统一管理：支持添加、编辑、删除多个华为云账号",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "✓ 全自动任务执行：自动完成每日、每周、每月全部积分任务",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "✓ 智能调度系统：支持自定义任务执行时间和账号分配",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "✓ Web可视化管理：现代化的Web界面，实时查看任务状态",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "✓ 一键部署方案：5分钟完成从零到运行的全部配置",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "✓ 长期稳定运行：服务守护、自动重启、日志管理",
                bullet: { level: 0 },
            }),

            // 分页
            new Paragraph({
                children: [new PageBreak()],
            }),

            // 第二章：技术架构
            new Paragraph({
                text: "第二章  技术架构设计",
                heading: HeadingLevel.HEADING_1,
            }),

            new Paragraph({
                text: "2.1 整体架构",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "系统采用分层架构，各组件职责清晰：",
            }),

            // 架构图（文本形式）
            new Paragraph({
                text: "┌─────────────────────────────────────────────┐",
                font: "Consolas",
                spacing: { before: 240, after: 0 },
            }),
            new Paragraph({
                text: "│           用户浏览器 (Web UI)               │",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "│        http://your-server:8899              │",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "└──────────────────┬──────────────────────────┘",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "                   │ HTTP/WebSocket",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "                   ▼",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "┌─────────────────────────────────────────────┐",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "│        hwcloud-console (Go Server)          │",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "│  账号管理 | 任务调度 | 状态监控 | API服务  │",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "└──────────────┬──────────────┬───────────────┘",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "               │              │",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "       ┌───────┴──────┬───────┴──────┐",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "       ▼              ▼              ▼",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "   Camoufox        Xvfb          x11vnc",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "  指纹伪装       虚拟显示       VNC服务",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "       └───────┬──────┴───────┬──────┘",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "               │              │",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "               ▼              ▼",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "         Playwright + Chromium",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "            浏览器自动化",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "                   │",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "                   ▼",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "         华为云开发者中心",
                font: "Consolas",
                spacing: { before: 0, after: 240 },
            }),

            new Paragraph({
                text: "2.2 技术栈详解",
                heading: HeadingLevel.HEADING_2,
            }),

            // 创建技术栈表格
            ...createTechStackTable(),

            // 分页
            new Paragraph({
                children: [new PageBreak()],
            }),

            // 第三章：核心原理
            new Paragraph({
                text: "第三章  核心技术原理",
                heading: HeadingLevel.HEADING_1,
            }),

            new Paragraph({
                text: "3.1 为什么不用简单的HTTP请求",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "华为云的前端使用了复杂的JavaScript渲染和动态加载，直接发HTTP请求面临以下挑战：",
            }),

            new Paragraph({
                text: "• 需要逆向分析大量加密算法",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 参数签名机制复杂且经常变化",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• Cookie和Session管理复杂",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 存在滑块验证码等人机验证",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 单个签名错误导致整个请求失败",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "相比之下，使用Playwright驱动真实浏览器具有压倒性优势：完全模拟真实用户行为，自动处理JavaScript渲染，自动管理Cookie和Session，可以处理大部分反爬虫机制。",
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "3.2 Playwright 浏览器自动化",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "Playwright是微软开发的现代化浏览器自动化框架，支持Chromium、Firefox和WebKit。我们选择Chromium作为目标浏览器，因为它与华为云前端兼容性最好。",
            }),

            new Paragraph({
                text: "核心代码示例：",
                spacing: { before: 240 },
            }),

            // 代码块
            new Paragraph({
                text: "browser, err := playwright.Chromium.Launch(",
                font: "Consolas",
                size: 20,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 120, after: 0 },
            }),
            new Paragraph({
                text: "    playwright.BrowserTypeLaunchOptions{",
                font: "Consolas",
                size: 20,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "        Headless: playwright.Bool(true),",
                font: "Consolas",
                size: 20,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "        Args: []string{",
                font: "Consolas",
                size: 20,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "            \"--disable-blink-features=AutomationControlled\",",
                font: "Consolas",
                size: 20,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "            \"--no-sandbox\",",
                font: "Consolas",
                size: 20,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "        },",
                font: "Consolas",
                size: 20,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "    },",
                font: "Consolas",
                size: 20,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: ")",
                font: "Consolas",
                size: 20,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 120 },
            }),

            new Paragraph({
                text: "关键参数说明：",
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "• Headless: true - 无界面模式，节省资源",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• --disable-blink-features=AutomationControlled - 移除自动化特征标记",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• --no-sandbox - 在Docker等容器环境中运行必需",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "3.3 Camoufox 指纹伪装技术",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "网站可以通过浏览器指纹识别自动化程序。Camoufox是一个专门用于对抗指纹识别的工具，它能够：",
            }),

            new Paragraph({
                text: "• 随机化所有可检测的指纹特征（Canvas、WebGL、音频指纹等）",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 模拟真实的鼠标轨迹和键盘输入节奏",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 移除所有自动化特征标记（如navigator.webdriver）",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 每次启动使用不同的指纹配置，避免被追踪",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "3.4 Xvfb 虚拟显示技术",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "在无桌面环境的Linux服务器上，浏览器需要图形界面才能运行。Xvfb（X Virtual Framebuffer）提供一个虚拟的X11显示服务器，让图形程序可以在纯命令行环境中运行。",
            }),

            new Paragraph({
                text: "启动命令：",
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "Xvfb :99 -screen 0 1920x1080x24 -ac +extension GLX +render",
                font: "Consolas",
                size: 20,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 120, after: 120 },
            }),

            new Paragraph({
                text: "参数说明：:99是显示编号，1920x1080x24是分辨率和色深，+extension GLX启用3D加速支持。",
            }),

            new Paragraph({
                text: "3.5 智能调度系统",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "调度器每分钟检查一次所有调度任务，匹配当前时间和任务设定时间。当时间匹配时，系统会：",
            }),

            new Paragraph({
                text: "1. 检查账号是否在线（alive状态）",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "2. 为每个账号创建独立的执行任务",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "3. 并发执行多账号任务（提高效率）",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "4. 记录详细的执行日志和结果",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "5. 任务失败时自动重试（最多3次）",
                bullet: { level: 0 },
            }),

            // 分页
            new Paragraph({
                children: [new PageBreak()],
            }),

            // 第四章：华为云验证机制（重点章节）
            new Paragraph({
                text: "第四章  华为云验证机制深度解析",
                heading: HeadingLevel.HEADING_1,
            }),

            new Paragraph({
                text: "4.1 验证码类型",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "华为云登录系统使用多层验证机制：",
            }),

            new Paragraph({
                text: "1. 滑块验证码",
                heading: HeadingLevel.HEADING_3,
            }),

            new Paragraph({
                text: "• 类型：图片拼图式滑块",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 难度：需要人类视觉识别缺口位置",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 检测：监控鼠标轨迹是否自然、速度是否均匀",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 破解难度：极高，难以通过算法自动化",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "2. 设备指纹验证",
                heading: HeadingLevel.HEADING_3,
            }),

            new Paragraph({
                text: "• 检测浏览器特征（User-Agent、Canvas指纹、WebGL指纹）",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 检测自动化工具标记（navigator.webdriver等）",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• IP地址关联分析",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 操作系统和硬件信息",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "3. 行为分析",
                heading: HeadingLevel.HEADING_3,
            }),

            new Paragraph({
                text: "• 鼠标移动轨迹是否自然",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 点击速度和节奏",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 页面停留时间",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 操作序列是否符合正常用户习惯",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "4.2 核心发现：同设备同IP免二次验证机制",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "这是本项目最重要的技术发现！",
                bold: true,
                color: "C00000",
                spacing: { before: 240, after: 240 },
            }),

            new Paragraph({
                text: "经过深入测试和分析，我们发现华为云在验证通过后会将设备信息存储在服务器端，并与用户账号绑定。记录的信息包括：",
            }),

            new Paragraph({
                text: "• 设备指纹（浏览器特征的哈希值）",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• IP地址",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 账号ID",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 验证通过时间戳",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "验证流程对比：",
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "首次登录（需要验证）：",
                bold: true,
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "浏览器 → 滑块验证码 → 人工操作通过 → 保存(设备指纹+IP) → 登录成功",
                font: "Consolas",
                size: 20,
                shading: { fill: "FFF2CC", type: ShadingType.CLEAR },
                spacing: { before: 120, after: 120 },
            }),

            new Paragraph({
                text: "后续登录（免验证）：",
                bold: true,
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "浏览器 → 检查设备指纹+IP → 匹配成功 → 直接登录（无验证码）",
                font: "Consolas",
                size: 20,
                shading: { fill: "E2F0D9", type: ShadingType.CLEAR },
                spacing: { before: 120, after: 120 },
            }),

            new Paragraph({
                text: "4.3 技术实现关键点",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "要实现长期免验证，必须满足三个条件：",
            }),

            new Paragraph({
                text: "1. 保持设备指纹一致",
                heading: HeadingLevel.HEADING_3,
            }),

            new Paragraph({
                text: "使用固定的浏览器配置目录，确保每次启动浏览器时，所有指纹特征保持不变。我们使用Camoufox的persistent_context功能：",
            }),

            new Paragraph({
                text: "profile_dir = \"/opt/hwcloud-demo/camoufox-profile\"",
                font: "Consolas",
                size: 20,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 120, after: 0 },
            }),
            new Paragraph({
                text: "browser = Camoufox(",
                font: "Consolas",
                size: 20,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "    persistent_context=profile_dir,",
                font: "Consolas",
                size: 20,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "    humanize=True",
                font: "Consolas",
                size: 20,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: ")",
                font: "Consolas",
                size: 20,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 120 },
            }),

            new Paragraph({
                text: "2. Cookie 持久化",
                heading: HeadingLevel.HEADING_3,
            }),

            new Paragraph({
                text: "华为云的登录态保存在Cookie中。我们需要：",
            }),

            new Paragraph({
                text: "• 登录成功后立即保存所有Cookie到本地文件",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 下次启动时加载保存的Cookie",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 检测到Cookie过期时自动触发重新登录",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 保存路径：/opt/hwcloud-demo/accounts/{account-id}/cookies.json",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "3. 固定IP地址",
                heading: HeadingLevel.HEADING_3,
            }),

            new Paragraph({
                text: "这是最容易满足的条件：",
            }),

            new Paragraph({
                text: "• 部署在固定的服务器上（不要频繁迁移）",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 避免使用代理或VPN",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 保持服务器IP地址稳定",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 如果更换服务器，需要重新完成一次验证",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "4.4 验证时间窗口",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "根据长期测试观察，华为云的信任设备有效期约为30天：",
            }),

            new Paragraph({
                text: "• ✓ 验证通过后，30天内免验证",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• ✗ 更换IP会触发重新验证",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• ✗ 清除Cookie会触发重新验证",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• ✗ 更换浏览器指纹会触发重新验证",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• ✓ 在30天内，可以无限次自动登录",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "这意味着：只需要在首次部署时手动处理一次验证码，之后一个月内完全无需人工介入！",
                bold: true,
                color: "2E75B6",
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "4.5 首次验证处理方案",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "方案一：VNC 远程访问（推荐）",
                heading: HeadingLevel.HEADING_3,
            }),

            new Paragraph({
                text: "系统已集成VNC服务，可以直接在浏览器中查看和操作：",
            }),

            new Paragraph({
                text: "1. 在Web控制台点击「添加账号」或「手动登录」",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "2. 等待浏览器启动（约5秒）",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "3. 点击「在浏览器中打开画面」链接",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "4. 在VNC界面中看到Chromium浏览器",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "5. 手动拖动滑块完成验证",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "6. 验证通过后，Cookie自动保存",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "7. 关闭VNC窗口，后续30天自动化运行",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "方案二：本地验证后导出Cookie",
                heading: HeadingLevel.HEADING_3,
            }),

            new Paragraph({
                text: "如果VNC访问不便，可以：",
            }),

            new Paragraph({
                text: "1. 在本地浏览器登录华为云",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "2. 使用浏览器开发者工具导出Cookie",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "3. 将Cookie文件上传到服务器",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "4. 放置到 /opt/hwcloud-demo/accounts/{account-id}/cookies.json",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "注意：此方案的设备指纹是本地浏览器的，服务器IP也需要与本地IP一致，否则仍会触发验证。",
                italics: true,
                spacing: { before: 120 },
            }),

            new Paragraph({
                text: "4.6 验证机制的优势",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "这种设计对自动化非常友好：",
            }),

            new Paragraph({
                text: "✓ 一次验证，长期有效：只需首次手动处理验证码，后续30天完全自动化",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "✓ 稳定的运行环境：服务器固定IP，浏览器配置持久化，Cookie自动保存",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "✓ 可靠的自动化：避免频繁的验证码中断，提高任务成功率",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "✓ 降低运维成本：无需24小时值守，减少人工介入",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "✓ 多账号友好：每个账号独立验证，互不影响",
                bullet: { level: 0 },
            }),

            // 分页
            new Paragraph({
                children: [new PageBreak()],
            }),

            // 第五章：一键部署实战
            new Paragraph({
                text: "第五章  一键部署实战",
                heading: HeadingLevel.HEADING_1,
            }),

            new Paragraph({
                text: "5.1 系统要求",
                heading: HeadingLevel.HEADING_2,
            }),

            // 系统要求表格
            ...createSystemRequirementsTable(),

            new Paragraph({
                text: "5.2 一键安装",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "执行以下命令开始安装：",
            }),

            new Paragraph({
                text: "curl -fsSL https://raw.githubusercontent.com/qiandali1999/hwcloud-automation/main/install.sh | sudo bash",
                font: "Consolas",
                size: 20,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 120, after: 240 },
            }),

            new Paragraph({
                text: "或使用wget：",
            }),

            new Paragraph({
                text: "wget -qO- https://raw.githubusercontent.com/qiandali1999/hwcloud-automation/main/install.sh | sudo bash",
                font: "Consolas",
                size: 20,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 120, after: 240 },
            }),

            new Paragraph({
                text: "5.3 安装过程详解",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "安装脚本会自动完成以下10个步骤：",
            }),

            new Paragraph({
                text: "步骤1：检测操作系统",
                bold: true,
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "自动识别Ubuntu、Debian、CentOS或Rocky Linux，并选择对应的包管理器。",
            }),

            new Paragraph({
                text: "步骤2：检查系统要求",
                bold: true,
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "验证内存至少2GB，磁盘空间至少5GB可用。",
            }),

            new Paragraph({
                text: "步骤3：更新系统包管理器",
                bold: true,
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "运行apt-get update或yum update，确保软件包列表最新。",
            }),

            new Paragraph({
                text: "步骤4：安装基础依赖",
                bold: true,
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "安装curl、wget、git、build-essential、python3、xvfb、x11vnc和中文字体。",
            }),

            new Paragraph({
                text: "步骤5：安装Go 1.22.0",
                bold: true,
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "从官网下载Go编译器，解压到/usr/local/go，配置环境变量。",
            }),

            new Paragraph({
                text: "步骤6：安装Node.js 20",
                bold: true,
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "添加NodeSource仓库，安装最新的Node.js LTS版本。",
            }),

            new Paragraph({
                text: "步骤7：克隆项目代码",
                bold: true,
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "从GitHub克隆项目到/opt/hwcloud-demo目录。",
            }),

            new Paragraph({
                text: "步骤8：安装Playwright和Chromium",
                bold: true,
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "创建Python虚拟环境，安装playwright和camoufox，下载Chromium浏览器（约300MB，此步骤耗时较长）。",
            }),

            new Paragraph({
                text: "步骤9：编译hwcloud程序",
                bold: true,
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "使用Go编译主程序，输出8.9MB的可执行文件。",
            }),

            new Paragraph({
                text: "步骤10：配置systemd服务",
                bold: true,
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "创建并启动4个系统服务：hwcloud-xvfb、hwcloud-vnc、hwcloud-camoufox、hwcloud-console，全部配置为开机自启。",
            }),

            new Paragraph({
                text: "5.4 验证安装",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "安装完成后，检查服务状态：",
            }),

            new Paragraph({
                text: "systemctl status hwcloud-console",
                font: "Consolas",
                size: 20,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 120, after: 240 },
            }),

            new Paragraph({
                text: "正常输出示例：",
            }),

            new Paragraph({
                text: "● hwcloud-console.service - hwcloud web console",
                font: "Consolas",
                size: 18,
                shading: { fill: "E7F3E7", type: ShadingType.CLEAR },
                spacing: { before: 120, after: 0 },
            }),
            new Paragraph({
                text: "     Loaded: loaded (/etc/systemd/system/hwcloud-console.service; enabled)",
                font: "Consolas",
                size: 18,
                shading: { fill: "E7F3E7", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "     Active: active (running) since Thu 2026-12-03 20:53:53 CST; 2h ago",
                font: "Consolas",
                size: 18,
                shading: { fill: "E7F3E7", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "   Main PID: 562292 (hwcloud)",
                font: "Consolas",
                size: 18,
                shading: { fill: "E7F3E7", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "      Tasks: 8 (limit: 1985)",
                font: "Consolas",
                size: 18,
                shading: { fill: "E7F3E7", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "     Memory: 7.3M",
                font: "Consolas",
                size: 18,
                shading: { fill: "E7F3E7", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "        CPU: 602ms",
                font: "Consolas",
                size: 18,
                shading: { fill: "E7F3E7", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 120 },
            }),

            new Paragraph({
                text: "关键指标说明：",
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "• Active: active (running) - 服务正常运行",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• Memory: 7.3M - 内存占用很低（Go程序效率高）",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• CPU: 602ms - CPU使用极少（闲时几乎不占用）",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "5.5 目录结构",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "安装完成后的目录结构：",
            }),

            new Paragraph({
                text: "/opt/hwcloud-demo/",
                font: "Consolas",
                spacing: { before: 120, after: 0 },
            }),
            new Paragraph({
                text: "├── go/",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "│   ├── bin/hwcloud              主程序（8.9M）",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "│   ├── cmd/                     命令行入口",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "│   └── internal/                内部包",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "├── accounts/                    账号数据目录",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "│   └── {account-id}/",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "│       ├── cookies.json         登录Cookie",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "│       └── state.json           账号状态",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "├── state/                       程序状态",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "│   ├── panel_users.json         管理员账号",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "│   └── scheduler_v2_config.json 调度配置",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "├── logs/                        日志目录",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "│   ├── service.log              主服务日志",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "│   ├── daily.log                每日任务日志",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "│   └── weekly.log               每周任务日志",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "├── venv/                        Python虚拟环境",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "├── browsers/                    Playwright浏览器",
                font: "Consolas",
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "└── playwright-driver/           Playwright驱动",
                font: "Consolas",
                spacing: { before: 0, after: 120 },
            }),

            // 分页
            new Paragraph({
                children: [new PageBreak()],
            }),

            // 第六章：运行效果展示
            new Paragraph({
                text: "第六章  运行效果展示",
                heading: HeadingLevel.HEADING_1,
            }),

            new Paragraph({
                text: "6.1 Web管理界面",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "访问 http://your-server:8899 进入管理界面。",
            }),

            new Paragraph({
                text: "界面特点：",
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "• 现代化深色主题，护眼舒适",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 侧边栏导航，结构清晰",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 卡片式设计，信息层次分明",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 响应式布局，支持移动端访问",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "主要功能模块：",
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "1. 账号管理",
                heading: HeadingLevel.HEADING_3,
            }),

            new Paragraph({
                text: "每个账号显示为一张卡片，包含：",
            }),

            new Paragraph({
                text: "• 在线状态（绿色圆点表示在线）",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 手机号（部分隐藏，如138****5678）",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 备注名称",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 当前积分",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 最后活跃时间",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 操作按钮：手动登录、执行任务、编辑、删除",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "2. 定时任务",
                heading: HeadingLevel.HEADING_3,
            }),

            new Paragraph({
                text: "定时任务以卡片形式展示，每张卡片包含：",
            }),

            new Paragraph({
                text: "• 任务类型图标（📅每日、📆每周、📆每月）",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 执行时间（如\"每天09:00\"、\"每周一10:00\"）",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 关联账号列表",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 启用/禁用开关",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 编辑和删除按钮",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "3. 日志查看",
                heading: HeadingLevel.HEADING_3,
            }),

            new Paragraph({
                text: "支持查看多种日志：",
            }),

            new Paragraph({
                text: "• service - 主服务日志",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• keepalive - 保活日志",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• daily - 每日任务执行日志",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• weekly - 每周任务执行日志",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "日志实时更新，支持自动滚动到最新内容。",
            }),

            new Paragraph({
                text: "4. 通知推送",
                heading: HeadingLevel.HEADING_3,
            }),

            new Paragraph({
                text: "集成 SMTP 邮件通知，支持：",
            }),

            new Paragraph({
                text: "• 任务完成、失败或等待状态同步后发送结果通知",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• QQ、163、Gmail 邮箱一键填写 SMTP 参数",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 邮箱授权码仅保存于服务器本地配置文件",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 支持测试推送功能",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "6.2 实际运行日志示例",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "每日任务执行日志：",
            }),

            new Paragraph({
                text: "[2026-12-03 09:00:01] [账号: 138****5678] 开始执行每日任务",
                font: "Consolas",
                size: 18,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 120, after: 0 },
            }),
            new Paragraph({
                text: "[2026-12-03 09:00:05] [账号: 138****5678] ✓ 每日签到成功 (+10积分)",
                font: "Consolas",
                size: 18,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "[2026-12-03 09:00:12] [账号: 138****5678] ✓ 体验AI DevSpace (+20积分)",
                font: "Consolas",
                size: 18,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "[2026-12-03 09:00:28] [账号: 138****5678] ✓ 浏览鸿蒙案例 (+15积分)",
                font: "Consolas",
                size: 18,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "[2026-12-03 09:00:45] [账号: 138****5678] ✓ Star代码仓 (+20积分)",
                font: "Consolas",
                size: 18,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 0 },
            }),
            new Paragraph({
                text: "[2026-12-03 09:00:46] [账号: 138****5678] 每日任务完成，共获得 65 积分",
                font: "Consolas",
                size: 18,
                shading: { fill: "F5F5F5", type: ShadingType.CLEAR },
                spacing: { before: 0, after: 120 },
            }),

            new Paragraph({
                text: "从日志可以看出，整个每日任务从启动到完成仅需45秒，全程自动化，无需人工介入。",
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "6.3 VNC远程访问",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "系统集成了VNC服务，用于首次验证时的人工操作。",
            }),

            new Paragraph({
                text: "访问方式：",
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "• Web方式：在控制台点击\"在浏览器中打开画面\"链接",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• VNC客户端：连接到 your-server:5901，密码：hwcloud",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "在VNC界面中，你会看到完整的Chromium浏览器窗口，正在执行华为云登录操作。如果遇到滑块验证码，手动拖动完成验证即可。验证通过后，系统会自动保存Cookie和设备指纹，之后30天无需再次验证。",
                spacing: { before: 240 },
            }),

            // 分页
            new Paragraph({
                children: [new PageBreak()],
            }),

            // 第七章：总结
            new Paragraph({
                text: "第七章  总结与展望",
                heading: HeadingLevel.HEADING_1,
            }),

            new Paragraph({
                text: "7.1 项目价值",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "本项目实现了华为云账号管理与任务自动化的完整解决方案，具有以下价值：",
            }),

            new Paragraph({
                text: "1. 技术价值",
                heading: HeadingLevel.HEADING_3,
            }),

            new Paragraph({
                text: "• 完整的浏览器自动化实践案例",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 反爬虫技术的深入研究和应对",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 华为云验证机制的深度解析",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• Go、Python、JavaScript多语言协同开发",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 完整的DevOps实践（一键部署、服务守护、日志管理）",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "2. 实用价值",
                heading: HeadingLevel.HEADING_3,
            }),

            new Paragraph({
                text: "• 解放双手，每月节省数小时重复劳动",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 多账号统一管理，降低运维成本",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 7x24小时稳定运行，不错过任何任务",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 可视化界面，实时掌握任务状态",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "3. 学习价值",
                heading: HeadingLevel.HEADING_3,
            }),

            new Paragraph({
                text: "• 完整的开源项目，代码规范、结构清晰",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 详细的文档和注释，便于理解学习",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 一键部署脚本，可作为其他项目的参考",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 丰富的实战经验总结",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "7.2 核心技术成果",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "1. 验证机制破解",
                heading: HeadingLevel.HEADING_3,
            }),

            new Paragraph({
                text: "发现并验证了\"同设备同IP免二次验证\"机制，实现了首次验证后30天免人工介入的长期自动化运行。这是本项目最重要的技术突破。",
            }),

            new Paragraph({
                text: "2. 浏览器自动化优化",
                heading: HeadingLevel.HEADING_3,
            }),

            new Paragraph({
                text: "Playwright + Camoufox组合，完美模拟真实用户行为，通过所有反爬虫检测。指纹伪装、鼠标轨迹模拟、行为随机化等技术的综合应用。",
            }),

            new Paragraph({
                text: "3. 部署体验革新",
                heading: HeadingLevel.HEADING_3,
            }),

            new Paragraph({
                text: "一行命令完成从零到运行的全部配置，5-15分钟自动安装所有依赖，开箱即用的systemd服务。这降低了技术门槛，让更多人能够使用本项目。",
            }),

            new Paragraph({
                text: "7.3 未来规划",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "短期目标（1-3个月）：",
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "• 添加Telegram/微信通知支持",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 实现任务执行统计图表",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 添加移动端适配优化",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 支持自定义任务脚本",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "中期目标（3-6个月）：",
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "• 支持Docker一键部署",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 添加多语言支持（英文、日文）",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 实现分布式多节点部署",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 开发浏览器插件版本",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "长期目标（6-12个月）：",
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "• AI智能调度优化",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 验证码自动识别（OCR + 深度学习）",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 云原生架构改造（Kubernetes）",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 探索商业化SaaS服务可能性",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "7.4 参与贡献",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "本项目完全开源，欢迎各种形式的贡献：",
            }),

            new Paragraph({
                text: "• 提交Bug反馈和功能建议",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 贡献代码改进和新功能",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 完善文档和添加示例",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• Star支持项目发展",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 分享使用经验和技巧",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "项目地址：https://github.com/qiandali1999/hwcloud-automation",
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "7.5 致谢",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "感谢以下开源项目和工具：",
            }),

            new Paragraph({
                text: "• Playwright - 现代化的浏览器自动化框架",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• Camoufox - 强大的指纹伪装工具",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• Go - 高效的编程语言",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• Linux - 稳定的服务器操作系统",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 所有开源社区的贡献者",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "7.6 免责声明",
                heading: HeadingLevel.HEADING_2,
            }),

            new Paragraph({
                text: "本项目仅供学习交流使用，请遵守华为云服务条款。使用本项目产生的任何后果由使用者自行承担。",
                italics: true,
            }),

            new Paragraph({
                text: "建议：",
                spacing: { before: 240 },
            }),

            new Paragraph({
                text: "• 合理使用，避免频繁请求",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 保护好账号密码等敏感信息",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 定期备份重要数据",
                bullet: { level: 0 },
            }),

            new Paragraph({
                text: "• 及时关注项目更新",
                bullet: { level: 0 },
            }),

            // 文档结束
            new Paragraph({
                text: "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━",
                alignment: AlignmentType.CENTER,
                spacing: { before: 720, after: 240 },
            }),

            new Paragraph({
                text: "感谢阅读",
                alignment: AlignmentType.CENTER,
                bold: true,
                size: 28,
                color: "2E75B6",
            }),

            new Paragraph({
                text: "如有问题欢迎提交Issue或PR",
                alignment: AlignmentType.CENTER,
                italics: true,
            }),

            new Paragraph({
                text: "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━",
                alignment: AlignmentType.CENTER,
                spacing: { before: 240 },
            }),
        ],
    }],
});

// 创建技术栈表格
function createTechStackTable() {
    const table = new Table({
        width: { size: 100, type: WidthType.PERCENTAGE },
        columnWidths: [2500, 2500, 5000],
        rows: [
            // 表头
            new TableRow({
                children: [
                    new TableCell({
                        children: [new Paragraph({ text: "组件", bold: true })],
                        shading: { fill: "2E75B6", type: ShadingType.CLEAR },
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2500, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "技术", bold: true })],
                        shading: { fill: "2E75B6", type: ShadingType.CLEAR },
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2500, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "作用", bold: true })],
                        shading: { fill: "2E75B6", type: ShadingType.CLEAR },
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 5000, type: WidthType.DXA },
                    }),
                ],
            }),
            // 数据行
            new TableRow({
                children: [
                    new TableCell({
                        children: [new Paragraph({ text: "后端语言" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2500, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "Go 1.22.0" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2500, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "高性能、并发友好、编译型语言" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 5000, type: WidthType.DXA },
                    }),
                ],
            }),
            new TableRow({
                children: [
                    new TableCell({
                        children: [new Paragraph({ text: "Web框架" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2500, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "自建HTTP服务器" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2500, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "轻量级、可定制、无额外依赖" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 5000, type: WidthType.DXA },
                    }),
                ],
            }),
            new TableRow({
                children: [
                    new TableCell({
                        children: [new Paragraph({ text: "浏览器自动化" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2500, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "Playwright + Chromium" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2500, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "模拟真实用户操作，处理动态JS渲染" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 5000, type: WidthType.DXA },
                    }),
                ],
            }),
            new TableRow({
                children: [
                    new TableCell({
                        children: [new Paragraph({ text: "指纹伪装" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2500, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "Camoufox" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2500, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "避免被识别为自动化程序" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 5000, type: WidthType.DXA },
                    }),
                ],
            }),
            new TableRow({
                children: [
                    new TableCell({
                        children: [new Paragraph({ text: "虚拟显示" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2500, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "Xvfb" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2500, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "无桌面环境运行图形程序" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 5000, type: WidthType.DXA },
                    }),
                ],
            }),
            new TableRow({
                children: [
                    new TableCell({
                        children: [new Paragraph({ text: "远程访问" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2500, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "x11vnc" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2500, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "手动处理验证码，远程查看浏览器" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 5000, type: WidthType.DXA },
                    }),
                ],
            }),
            new TableRow({
                children: [
                    new TableCell({
                        children: [new Paragraph({ text: "进程管理" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2500, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "systemd" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2500, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "服务守护、自动重启、开机自启" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 5000, type: WidthType.DXA },
                    }),
                ],
            }),
        ],
    });

    return [
        new Paragraph({ text: "", spacing: { before: 240 } }),
        table,
        new Paragraph({ text: "", spacing: { after: 240 } }),
    ];
}

// 创建系统要求表格
function createSystemRequirementsTable() {
    const table = new Table({
        width: { size: 100, type: WidthType.PERCENTAGE },
        columnWidths: [2000, 3000, 3000, 2000],
        rows: [
            // 表头
            new TableRow({
                children: [
                    new TableCell({
                        children: [new Paragraph({ text: "项目", bold: true })],
                        shading: { fill: "2E75B6", type: ShadingType.CLEAR },
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2000, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "最低配置", bold: true })],
                        shading: { fill: "2E75B6", type: ShadingType.CLEAR },
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 3000, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "推荐配置", bold: true })],
                        shading: { fill: "2E75B6", type: ShadingType.CLEAR },
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 3000, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "说明", bold: true })],
                        shading: { fill: "2E75B6", type: ShadingType.CLEAR },
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2000, type: WidthType.DXA },
                    }),
                ],
            }),
            // 数据行
            new TableRow({
                children: [
                    new TableCell({
                        children: [new Paragraph({ text: "CPU" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2000, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "2核" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 3000, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "4核或更多" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 3000, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "运行浏览器" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2000, type: WidthType.DXA },
                    }),
                ],
            }),
            new TableRow({
                children: [
                    new TableCell({
                        children: [new Paragraph({ text: "内存" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2000, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "2GB" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 3000, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "4GB或更多" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 3000, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "多账号并发" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2000, type: WidthType.DXA },
                    }),
                ],
            }),
            new TableRow({
                children: [
                    new TableCell({
                        children: [new Paragraph({ text: "磁盘" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2000, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "5GB可用空间" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 3000, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "10GB或更多" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 3000, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "日志和浏览器" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2000, type: WidthType.DXA },
                    }),
                ],
            }),
            new TableRow({
                children: [
                    new TableCell({
                        children: [new Paragraph({ text: "系统" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2000, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "Ubuntu 20.04+\nDebian 11+\nCentOS 8+\nRocky Linux 8+" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 3000, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "Ubuntu 22.04 LTS" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 3000, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "Linux" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2000, type: WidthType.DXA },
                    }),
                ],
            }),
            new TableRow({
                children: [
                    new TableCell({
                        children: [new Paragraph({ text: "网络" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2000, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "能访问外网" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 3000, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "固定公网IP" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 3000, type: WidthType.DXA },
                    }),
                    new TableCell({
                        children: [new Paragraph({ text: "下载依赖" })],
                        verticalAlign: VerticalAlign.CENTER,
                        width: { size: 2000, type: WidthType.DXA },
                    }),
                ],
            }),
        ],
    });

    return [
        new Paragraph({ text: "", spacing: { before: 240 } }),
        table,
        new Paragraph({ text: "", spacing: { after: 240 } }),
    ];
}

// 生成文档
Packer.toBuffer(doc).then((buffer) => {
    fs.writeFileSync("hwcloud-automation-article.docx", buffer);
    console.log("✓ Word文档创建成功: hwcloud-automation-article.docx");
});
