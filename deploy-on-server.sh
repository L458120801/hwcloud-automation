#!/usr/bin/env bash
# 在服务器上执行此脚本来部署 UI 更新
# 使用方法：在服务器上运行 bash deploy-on-server.sh

set -euo pipefail

echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "🚀 hwcloud UI 更新部署"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# 检查是否在服务器上
if [ ! -d "/opt/hwcloud-demo" ]; then
    echo "❌ 错误：未找到 /opt/hwcloud-demo 目录"
    echo "   请确保在正确的服务器上执行此脚本"
    exit 1
fi

cd /opt/hwcloud-demo

echo "📥 步骤 1/4: 拉取最新代码..."
git pull origin main
echo "✅ 代码已更新"
echo ""

echo "🔨 步骤 2/4: 编译新版本..."
cd go
go build -trimpath -ldflags="-s -w" -o /tmp/hwcloud.new ./cmd/hwcloud
if [ $? -ne 0 ]; then
    echo "❌ 编译失败"
    exit 1
fi
echo "✅ 编译成功: $(du -h /tmp/hwcloud.new | cut -f1)"
echo ""

echo "📦 步骤 3/4: 部署二进制文件..."
mkdir -p /opt/hwcloud-demo/go/bin
cp /tmp/hwcloud.new /opt/hwcloud-demo/go/bin/hwcloud
chmod +x /opt/hwcloud-demo/go/bin/hwcloud
echo "✅ 部署完成"
echo ""

echo "🔄 步骤 4/4: 重启服务..."
systemctl restart hwcloud
sleep 2

if systemctl is-active --quiet hwcloud; then
    echo "✅ 服务已启动"
    echo ""
    systemctl status hwcloud --no-pager -l | head -15
else
    echo "❌ 服务启动失败"
    echo ""
    systemctl status hwcloud --no-pager -l
    exit 1
fi

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "✅ 部署完成！"
echo ""
echo "📊 更新内容："
echo "  • 全新设计系统（深色主题）"
echo "  • 侧边栏导航布局"
echo "  • 现代化账号卡片"
echo "  • 优化的调度任务界面"
echo ""
echo "🌐 请在浏览器中刷新页面（Ctrl+Shift+R）查看新 UI"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
