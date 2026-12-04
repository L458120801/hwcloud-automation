const { Document, Packer, Paragraph, TextRun, HeadingLevel, AlignmentType, PageBreak, ImageRun } = require('docx');
const fs = require('fs');

const doc = new Document({
    creator: "hwcloud-automation",
    title: "解放双手！一个让华为云积分自动到手的神器",
    description: "华为云自动化平台使用指南",

    styles: {
        default: {
            document: {
                run: {
                    font: "Microsoft YaHei",
                    size: 24,
                },
                paragraph: {
                    spacing: { line: 360, before: 100, after: 100 }
                }
            },
            heading1: {
                run: { font: "Microsoft YaHei", size: 36, bold: true, color: "2E75B6" },
                paragraph: { spacing: { before: 480, after: 240 }, keepNext: true }
            },
            heading2: {
                run: { font: "Microsoft YaHei", size: 28, bold: true, color: "5B9BD5" },
                paragraph: { spacing: { before: 360, after: 180 }, keepNext: true }
            },
            heading3: {
                run: { font: "Microsoft YaHei", size: 24, bold: true, color: "5B9BD5" },
                paragraph: { spacing: { before: 240, after: 120 }, keepNext: true }
            }
        }
    },

    sections: [{
        properties: {
            page: {
                size: { width: 12240, height: 15840 },
                margin: { top: 1440, right: 1440, bottom: 1440, left: 1440 }
            }
        },
        children: [
            // 标题
            new Paragraph({
                alignment: AlignmentType.CENTER,
                spacing: { before: 1440, after: 480 },
                children: [
                    new TextRun({
                        text: "解放双手！",
                        font: "Microsoft YaHei",
                        size: 56,
                        bold: true,
                        color: "2E75B6"
                    })
                ]
            }),

            new Paragraph({
                alignment: AlignmentType.CENTER,
                spacing: { after: 240 },
                children: [
                    new TextRun({
                        text: "一个让华为云积分自动到手的神器",
                        font: "Microsoft YaHei",
                        size: 32,
                        color: "5B9BD5"
                    })
                ]
            }),

            new Paragraph({
                alignment: AlignmentType.CENTER,
                spacing: { before: 720, after: 1440 },
                children: [
                    new TextRun({
                        text: "从此告别每天手动签到，让积分自己涨起来",
                        font: "Microsoft YaHei",
                        size: 20,
                        italics: true,
                        color: "7F7F7F"
                    })
                ]
            }),

            new Paragraph({ children: [new PageBreak()] }),

            // 开篇
            new Paragraph({
                text: "你是不是也有这些烦恼？",
                heading: HeadingLevel.HEADING_1
            }),

            new Paragraph({
                text: "每天早上打开华为云，点击签到，浏览几个案例，Star几个代码仓库...然后获得几十个积分。日复一日，月复一月。"
            }),

            new Paragraph({
                text: "这些操作本身不难，但架不住每天都要做。有时候忙起来一忘记，当天的积分就没了。更别提如果你有好几个账号，那简直是灾难。",
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "作为技术人，我们最讨厌的就是重复劳动。于是我花了点时间，做了这个自动化工具。现在每天早上醒来，积分已经静悄悄地加到账户里了。",
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "今天就来分享一下这个工具，以及背后的一些有趣发现。",
                spacing: { before: 240 }
            }),

            new Paragraph({ children: [new PageBreak()] }),

            // 第一部分：能做什么
            new Paragraph({
                text: "这个工具能帮你做什么？",
                heading: HeadingLevel.HEADING_1
            }),

            new Paragraph({
                text: "简单来说：所有华为云开发者成长中心的积分任务，它都能自动帮你完成。"
            }),

            new Paragraph({
                text: "每日任务",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "• 每日签到 (+10积分)",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 体验AI DevSpace (+20积分)",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 浏览鸿蒙案例 (+15积分)",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• Star代码仓库 (+20积分)",
                bullet: { level: 0 }
            }),

            new Paragraph({
                text: "每天自动执行，稳定获得65积分。一个月下来就是1950积分，可以兑换不少云资源了。",
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "每周任务",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "• 完成云实验 (+60积分)",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 提Issue (+60积分)",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• Star仓库 (+40积分)",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 参与开发者活动 (+30积分)",
                bullet: { level: 0 }
            }),

            new Paragraph({
                text: "每月任务",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "• 作品展览馆发布 (+100积分)",
                bullet: { level: 0 }
            }),

            new Paragraph({
                text: "更重要的是...",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "✓ 多账号管理：有几个账号就管理几个，统一在一个界面操作"
            }),
            new Paragraph({
                text: "✓ 定时执行：设置好时间，它会准点执行，不会忘记"
            }),
            new Paragraph({
                text: "✓ 任务报告：执行完会告诉你获得了多少积分，哪些任务成功了"
            }),
            new Paragraph({
                text: "✓ 一键部署：5分钟安装，配置一次终身使用"
            }),

            new Paragraph({ children: [new PageBreak()] }),

            // 第二部分：长什么样
            new Paragraph({
                text: "界面长什么样？",
                heading: HeadingLevel.HEADING_1
            }),

            new Paragraph({
                text: "我做了一个Web管理界面，现代化的深色主题，看着很舒服。"
            }),

            new Paragraph({
                text: "[截图位置1：控制台主界面]",
                alignment: AlignmentType.CENTER,
                spacing: { before: 360, after: 360 },
                italics: true,
                color: "7F7F7F"
            }),

            new Paragraph({
                text: "说明：打开HTML文件 demo_interface.html，这就是实际的界面。请截图后插入到这里。",
                alignment: AlignmentType.CENTER,
                spacing: { after: 480 },
                size: 20,
                color: "C00000"
            }),

            new Paragraph({
                text: "账号卡片",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "每个账号显示为一张卡片，一眼就能看到："
            }),

            new Paragraph({
                text: "• 账号昵称和手机号（手机号会部分隐藏，保护隐私）",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 在线状态 - 绿色小点表示账号正常",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 当前积分 - 大大的数字，很醒目",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 今日获得 - 看看今天赚了多少分",
                bullet: { level: 0 }
            }),

            new Paragraph({
                text: "卡片下方有几个按钮：",
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "• 手动登录 - 偶尔需要重新登录时用",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 执行日常/周常 - 不想等定时任务，想现在就执行",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 编辑 - 修改备注名称",
                bullet: { level: 0 }
            }),

            new Paragraph({
                text: "定时任务",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "这是整个系统的核心功能。你可以设置："
            }),

            new Paragraph({
                text: "• 每天9点，自动执行所有账号的每日任务",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 每周一10点，执行每周任务",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 每月1号11点，执行每月任务",
                bullet: { level: 0 }
            }),

            new Paragraph({
                text: "每个定时任务都显示为一张卡片，右边有个开关。想暂停某个任务，直接关掉开关就行。",
                spacing: { before: 240 }
            }),

            new Paragraph({ children: [new PageBreak()] }),

            // 第三部分：最有趣的发现
            new Paragraph({
                text: "最有趣的发现：30天免验证码",
                heading: HeadingLevel.HEADING_1
            }),

            new Paragraph({
                text: "做这个工具的时候，最头疼的就是验证码。华为云的滑块验证码还是挺难搞的。",
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "但后来发现了一个有意思的机制："
            }),

            new Paragraph({
                text: "只要你在同一台服务器（IP地址不变）、使用同一个浏览器配置（设备指纹不变）登录过一次，华为云会记住你这个\"信任设备\"。",
                bold: true,
                color: "2E75B6",
                spacing: { before: 240, after: 240 }
            }),

            new Paragraph({
                text: "之后30天内，再次登录完全不需要验证码，直接进！"
            }),

            new Paragraph({
                text: "这意味着什么？",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "1. 首次部署时，你需要手动处理一次验证码",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "2. 之后整整一个月，完全自动化，零人工介入",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "3. 一个月后再处理一次验证码就行",
                bullet: { level: 0 }
            }),

            new Paragraph({
                text: "怎么处理验证码？",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "我在工具里集成了VNC远程访问。第一次添加账号的时候，你可以："
            }),

            new Paragraph({
                text: "1. 在Web界面点击\"添加账号\"",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "2. 输入手机号和密码",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "3. 点击\"在浏览器中打开画面\"",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "4. 在弹出的VNC窗口里，你会看到正在运行的浏览器",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "5. 手动拖动滑块完成验证",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "6. 验证成功后，系统自动保存登录状态",
                bullet: { level: 0 }
            }),

            new Paragraph({
                text: "整个过程大概30秒。之后一个月内，你都不用再管它了。",
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "[截图位置2：VNC界面]",
                alignment: AlignmentType.CENTER,
                spacing: { before: 360, after: 240 },
                italics: true,
                color: "7F7F7F"
            }),

            new Paragraph({
                text: "建议：用手机或其他设备访问服务器IP:5901，使用VNC客户端连接，就能看到浏览器界面。",
                alignment: AlignmentType.CENTER,
                spacing: { after: 480 },
                size: 20,
                color: "C00000"
            }),

            new Paragraph({ children: [new PageBreak()] }),

            // 第四部分：怎么用
            new Paragraph({
                text: "怎么用？5分钟搞定",
                heading: HeadingLevel.HEADING_1
            }),

            new Paragraph({
                text: "需要准备什么？",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "• 一台Linux服务器（推荐Ubuntu 22.04）",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 2GB内存、5GB硬盘空间",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 能访问外网（需要下载一些依赖）",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 一个固定的公网IP（这样才能保持30天免验证）",
                bullet: { level: 0 }
            }),

            new Paragraph({
                text: "阿里云、腾讯云、华为云的最便宜的云服务器就够用了。如果你已经有服务器，那就更好了。",
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "安装步骤",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "真的就一行命令："
            }),

            new Paragraph({
                text: "curl -fsSL https://raw.githubusercontent.com/qiandali1999/hwcloud-automation/main/install.sh | sudo bash",
                font: "Consolas",
                size: 20,
                spacing: { before: 240, after: 240 }
            }),

            new Paragraph({
                text: "脚本会自动帮你安装所有东西："
            }),

            new Paragraph({
                text: "• Go语言（编译主程序用）",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• Python和Playwright（浏览器自动化）",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• Chromium浏览器",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 虚拟显示和VNC服务",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 配置系统服务，开机自启",
                bullet: { level: 0 }
            }),

            new Paragraph({
                text: "整个过程大概5-15分钟（主要时间花在下载Chromium浏览器上）。",
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "装完之后，访问 http://你的服务器IP:8899 就能看到管理界面了。",
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "第一次使用",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "1. 打开管理界面",
                bold: true,
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "第一次访问会要求设置管理员账号和密码。这是用来登录管理界面的，不是华为云账号。"
            }),

            new Paragraph({
                text: "2. 添加华为云账号",
                bold: true,
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "点击右上角的\"+添加账号\"按钮，输入你的华为云账号（手机号）和密码。"
            }),

            new Paragraph({
                text: "如果遇到滑块验证码，点击\"在浏览器中打开画面\"，在VNC窗口里手动完成验证就行。"
            }),

            new Paragraph({
                text: "3. 设置定时任务",
                bold: true,
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "切换到\"定时任务\"页面，点击\"+新增调度\"："
            }),

            new Paragraph({
                text: "• 任务类型：选择\"每日任务\"",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 执行时间：比如09:00",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 执行账号：选择你刚才添加的账号",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 点击保存",
                bullet: { level: 0 }
            }),

            new Paragraph({
                text: "同样的方法，可以再添加每周任务和每月任务。",
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "4. 完成！",
                bold: true,
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "从此以后，系统会按照你设置的时间自动执行任务。你只需要偶尔打开界面看看积分涨了多少就行。"
            }),

            new Paragraph({ children: [new PageBreak()] }),

            // 第五部分：实际效果
            new Paragraph({
                text: "实际效果怎么样？",
                heading: HeadingLevel.HEADING_1
            }),

            new Paragraph({
                text: "我自己用了一个多月，效果非常稳定。"
            }),

            new Paragraph({
                text: "积分收益",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "• 每日任务：65积分/天",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 每周任务：190积分/周",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 每月任务：100积分/月",
                bullet: { level: 0 }
            }),

            new Paragraph({
                text: "一个月下来，单个账号能稳定获得 2000+ 积分。",
                bold: true,
                color: "2E75B6",
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "如果你有3个账号，那就是6000+积分，可以兑换不少东西了。",
                spacing: { before: 120 }
            }),

            new Paragraph({
                text: "运行日志",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "系统会详细记录每次任务的执行情况。比如某天早上9点的日志：",
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "[2026-12-03 09:00:01] [账号: 138****5678] 开始执行每日任务",
                font: "Consolas",
                size: 18,
                spacing: { before: 240, after: 0 }
            }),
            new Paragraph({
                text: "[2026-12-03 09:00:05] [账号: 138****5678] ✓ 每日签到成功 (+10积分)",
                font: "Consolas",
                size: 18,
                spacing: { before: 0, after: 0 }
            }),
            new Paragraph({
                text: "[2026-12-03 09:00:12] [账号: 138****5678] ✓ 体验AI DevSpace (+20积分)",
                font: "Consolas",
                size: 18,
                spacing: { before: 0, after: 0 }
            }),
            new Paragraph({
                text: "[2026-12-03 09:00:28] [账号: 138****5678] ✓ 浏览鸿蒙案例 (+15积分)",
                font: "Consolas",
                size: 18,
                spacing: { before: 0, after: 0 }
            }),
            new Paragraph({
                text: "[2026-12-03 09:00:45] [账号: 138****5678] ✓ Star代码仓 (+20积分)",
                font: "Consolas",
                size: 18,
                spacing: { before: 0, after: 0 }
            }),
            new Paragraph({
                text: "[2026-12-03 09:00:46] [账号: 138****5678] 每日任务完成，共获得 65 积分",
                font: "Consolas",
                size: 18,
                spacing: { before: 0, after: 240 }
            }),

            new Paragraph({
                text: "从启动到完成，只用了45秒。而且全程自动，完全不需要人工介入。"
            }),

            new Paragraph({
                text: "资源占用",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "这个工具非常省资源："
            }),

            new Paragraph({
                text: "• 内存：常驻只占用7MB左右",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• CPU：闲时几乎不占用，执行任务时也就10%左右",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 磁盘：整套程序加浏览器大概2GB",
                bullet: { level: 0 }
            }),

            new Paragraph({
                text: "放在服务器上跑，完全不影响其他服务。",
                spacing: { before: 240 }
            }),

            new Paragraph({ children: [new PageBreak()] }),

            // 第六部分：一些提示
            new Paragraph({
                text: "一些使用提示",
                heading: HeadingLevel.HEADING_1
            }),

            new Paragraph({
                text: "多账号管理技巧",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "如果你有多个账号，建议错开执行时间："
            }),

            new Paragraph({
                text: "• 账号A：每天09:00执行",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 账号B：每天12:00执行",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 账号C：每天15:00执行",
                bullet: { level: 0 }
            }),

            new Paragraph({
                text: "这样做有两个好处：一是分散服务器压力，二是避免所有账号同时操作被系统识别为异常。",
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "日志查看",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "界面上有个\"执行日志\"页面，可以实时查看任务执行情况。如果某个任务失败了，日志里会有详细的错误信息。"
            }),

            new Paragraph({
                text: "更新维护",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "工具会不定期更新，添加新功能或修复bug。更新很简单，SSH到服务器执行：",
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "cd /opt/hwcloud-demo",
                font: "Consolas",
                size: 20,
                spacing: { before: 120, after: 0 }
            }),
            new Paragraph({
                text: "sudo bash update.sh",
                font: "Consolas",
                size: 20,
                spacing: { before: 0, after: 240 }
            }),

            new Paragraph({
                text: "更新脚本会自动备份旧版本，万一新版本有问题可以快速回滚。"
            }),

            new Paragraph({
                text: "数据备份",
                heading: HeadingLevel.HEADING_2
            }),

            new Paragraph({
                text: "账号数据和配置都保存在 /opt/hwcloud-demo 目录下。建议定期备份：",
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "• accounts/ - 账号数据和Cookie",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• state/ - 管理员账号和调度配置",
                bullet: { level: 0 }
            }),

            new Paragraph({
                text: "定期把这两个文件夹打包下载到本地就行。",
                spacing: { before: 240 }
            }),

            new Paragraph({ children: [new PageBreak()] }),

            // 结尾
            new Paragraph({
                text: "写在最后",
                heading: HeadingLevel.HEADING_1
            }),

            new Paragraph({
                text: "这个工具我用了一个多月，确实解放了双手。每天早上看到积分自动增加，还是挺有成就感的。"
            }),

            new Paragraph({
                text: "更重要的是，这是一个完全开源的项目。代码都在GitHub上，你可以自己审查、修改、改进。",
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "GitHub地址：https://github.com/qiandali1999/hwcloud-automation",
                font: "Consolas",
                size: 20,
                spacing: { before: 240, after: 240 }
            }),

            new Paragraph({
                text: "如果你也在用华为云，觉得每天手动签到很麻烦，不妨试试这个工具。"
            }),

            new Paragraph({
                text: "如果遇到问题，欢迎提Issue。如果有好的想法，也欢迎提PR。",
                spacing: { before: 240 }
            }),

            new Paragraph({
                text: "最后提醒一下：",
                spacing: { before: 480 }
            }),

            new Paragraph({
                text: "• 这个工具仅供个人学习使用",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 请遵守华为云的服务条款",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 保护好你的账号密码",
                bullet: { level: 0 }
            }),
            new Paragraph({
                text: "• 合理使用，不要频繁请求",
                bullet: { level: 0 }
            }),

            new Paragraph({
                text: "━━━━━━━━━━━━━━━━━━━━━━━━━━━━",
                alignment: AlignmentType.CENTER,
                spacing: { before: 720, after: 240 }
            }),

            new Paragraph({
                alignment: AlignmentType.CENTER,
                children: [
                    new TextRun({
                        text: "好了，就到这里",
                        bold: true,
                        size: 28,
                        color: "2E75B6"
                    })
                ]
            }),

            new Paragraph({
                alignment: AlignmentType.CENTER,
                spacing: { before: 120 },
                children: [
                    new TextRun({
                        text: "如果觉得有用，记得点个Star ⭐",
                        italics: true
                    })
                ]
            }),

            new Paragraph({
                text: "━━━━━━━━━━━━━━━━━━━━━━━━━━━━",
                alignment: AlignmentType.CENTER,
                spacing: { before: 240 }
            })
        ]
    }]
});

Packer.toBuffer(doc).then(buffer => {
    fs.writeFileSync("hwcloud-article.docx", buffer);
    console.log("✓ 文章创建成功: hwcloud-article.docx");
});
