#!/usr/bin/env bash
#
# UI 更新部署脚本
# 用途：重新编译包含新UI的程序并部署到服务器
#

set -euo pipefail

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;36m'
NC='\033[0m' # No Color

info() { echo -e "${BLUE}[部署]${NC} $*"; }
ok()   { echo -e "${GREEN}[部署]${NC} $*"; }
warn() { echo -e "${YELLOW}[部署]${NC} $*"; }
die()  { echo -e "${RED}[部署] 错误:${NC} $*" >&2; exit 1; }

# 检测脚本所在目录
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
GO_DIR="$SCRIPT_DIR/go"

info "UI 更新部署脚本"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# 步骤 1: 检查 Go 环境
info "步骤 1/4: 检查 Go 环境..."
if ! command -v go &> /dev/null; then
    die "未找到 Go 编译器。请先安装 Go 1.21+ 或在服务器上编译。"
fi

GO_VERSION=$(go version | awk '{print $3}')
ok "找到 Go: $GO_VERSION"
echo ""

# 步骤 2: 编译新版本
info "步骤 2/4: 编译新版本（包含新UI）..."
cd "$GO_DIR"

CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /tmp/hwcloud.new ./cmd/hwcloud

if [ $? -ne 0 ]; then
    die "编译失败"
fi

FILE_SIZE=$(du -h /tmp/hwcloud.new | cut -f1)
ok "编译成功: /tmp/hwcloud.new ($FILE_SIZE)"
echo ""

# 步骤 3: 部署到服务器
info "步骤 3/4: 部署到服务器..."
echo "请选择部署方式："
echo "  1) 本地部署（程序运行在本机）"
echo "  2) 远程部署（通过 SSH 部署到远程服务器）"
echo ""
read -p "请输入选项 (1/2): " DEPLOY_MODE

if [ "$DEPLOY_MODE" = "1" ]; then
    # 本地部署
    TARGET_PATH="/opt/hwcloud-demo/go/bin/hwcloud"

    if [ ! -d "/opt/hwcloud-demo/go/bin" ]; then
        warn "目录 /opt/hwcloud-demo/go/bin 不存在，正在创建..."
        sudo mkdir -p /opt/hwcloud-demo/go/bin
    fi

    info "正在部署到 $TARGET_PATH..."
    sudo cp /tmp/hwcloud.new "$TARGET_PATH"
    sudo chmod +x "$TARGET_PATH"
    ok "部署成功"

    # 重启服务
    info "步骤 4/4: 重启服务..."
    if systemctl is-active --quiet hwcloud; then
        info "正在重启 hwcloud 服务..."
        sudo systemctl restart hwcloud
        sleep 2

        if systemctl is-active --quiet hwcloud; then
            ok "服务重启成功"
        else
            warn "服务可能未正常启动，请检查: sudo systemctl status hwcloud"
        fi
    else
        warn "hwcloud 服务未运行，请手动启动: sudo systemctl start hwcloud"
    fi

elif [ "$DEPLOY_MODE" = "2" ]; then
    # 远程部署
    read -p "请输入服务器地址 (例如: root@192.168.1.100): " REMOTE_HOST

    if [ -z "$REMOTE_HOST" ]; then
        die "服务器地址不能为空"
    fi

    info "正在上传到 $REMOTE_HOST..."
    scp /tmp/hwcloud.new "$REMOTE_HOST:/tmp/hwcloud.new"

    info "正在部署并重启服务..."
    ssh "$REMOTE_HOST" bash -c "'
        set -e
        sudo cp /tmp/hwcloud.new /opt/hwcloud-demo/go/bin/hwcloud
        sudo chmod +x /opt/hwcloud-demo/go/bin/hwcloud
        sudo systemctl restart hwcloud
        sleep 2
        systemctl is-active hwcloud && echo \"✓ 服务已启动\" || echo \"✗ 服务启动失败\"
    '"

    ok "远程部署完成"
else
    die "无效的选项"
fi

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
ok "部署完成！"
echo ""
info "新UI特性："
echo "  • 现代化深色主题设计"
echo "  • 侧边栏导航布局"
echo "  • 卡片式账号展示"
echo "  • 优化的调度任务界面"
echo "  • 更清晰的视觉层次"
echo ""
info "请在浏览器中刷新页面查看新UI"
