# 华为云成长中心自动化工具

华为云开发者成长中心的自动化任务工具，支持自动完成每日、每周任务，包括签到、浏览案例、Star仓库、提Issue等。

## 功能特性

### 自动化任务
- ✅ **每日任务**：自动签到、体验AI DevSpace、浏览鸿蒙案例、Star代码仓
- ✅ **每周任务**：云实验、提Issue、Star仓库、开发者活动、赛事报名
- ✅ **每月任务**：作品展览馆发布
- ✅ **新增**：AI云原生实践中心任务支持

### 核心优化
- 🚀 **智能Star管理**：本地记录已Star仓库，避免重复检查
- 🔄 **自动登录**：会话过期时自动使用账密重新登录
- 📊 **Web管理面板**：可视化管理多账号，实时查看任务进度
- 🎯 **多账号支持**：支持管理多个华为云账号

## 项目结构

```
.
├── go/                  # Go语言主项目
│   ├── cmd/hwcloud/    # 主程序入口
│   ├── internal/       # 内部包
│   │   ├── task/      # 任务实现（包括新增的AI云原生任务）
│   │   ├── huawei/    # 华为云API封装
│   │   ├── browser/   # 浏览器自动化
│   │   └── web/       # Web管理面板
│   └── go.mod
├── deploy/             # 部署相关
│   ├── *.service      # systemd服务文件
│   ├── *.sh           # 自动化脚本
│   └── Dockerfile     # Docker配置
└── tools/              # 辅助工具脚本
```

## 技术栈

- **语言**：Go 1.23.1
- **浏览器自动化**：Playwright
- **Web框架**：自建HTTP服务器
- **部署**：systemd / Docker

## 最近更新 (2026-12-03)

### 新增功能
- ✨ 实现AI云原生实践中心任务自动化
  - 体验AI云原生实践案例（每日+30积分）
  - 给AI云原生开发实践中心提Issue（每周+60积分）

### 优化改进
- 🎯 鸿蒙Star任务智能优化
  - 新增本地已Star仓库记录机制
  - 自动过滤已Star仓库，避免重复检查
  - 核验成功后自动保存到记录
  - 30天自动重置或超过100个仓库时重置
  - 显著减少任务执行时间

### 技术改进
- 🔧 优化Star按钮检测逻辑
- 📝 完善日志输出，便于诊断问题
- 🚀 提升任务执行效率

## 使用说明

### 命令行使用

```bash
# 查看帮助
hwcloud --help

# 登录华为云账号
hwcloud login

# 查看任务状态
hwcloud check

# 执行每日任务
hwcloud daily

# 执行每周任务
hwcloud weekly

# 自动保活（会话过期时自动登录）
hwcloud keepalive --auto-login
```

### Web管理面板

```bash
# 启动Web服务（默认端口8899）
hwcloud serve --addr :8899
```

然后访问 `http://localhost:8899` 使用可视化管理界面。

## 部署

### 使用systemd（推荐）

项目包含完整的systemd服务文件，支持：
- 自动启动Web管理面板
- 定时执行每日/每周任务
- 自动保活机制
- 日志管理

详见 `deploy/` 目录下的配置文件。

## 注意事项

⚠️ **重要提示**
- 请勿在公开仓库中提交账号密码等敏感信息
- 建议使用环境变量或配置文件管理敏感数据
- 本工具仅供学习交流使用

## 开发

### 编译

```bash
cd go
go build -o hwcloud ./cmd/hwcloud
```

### 交叉编译（Linux）

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o hwcloud ./cmd/hwcloud
```

## 许可证

本项目仅供学习交流使用。

## 更新日志

### 2026-12-03
- 新增AI云原生实践中心任务支持
- 优化鸿蒙Star任务，实现本地记录机制
- 改进自动登录逻辑
- 完善日志输出

---

**Made with ❤️ for Huawei Cloud Developers**
