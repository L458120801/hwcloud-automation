#!/bin/bash
# 华为云任务自动探索脚本 - 在本地Mac上运行
# 功能：自动点击每个任务，记录完整交互流程、截图和页面内容

set -e

echo "=================================="
echo "华为云成长中心任务自动探索"
echo "=================================="
echo ""

# 检查Go是否安装
if ! command -v go &> /dev/null; then
    echo "❌ 错误：未找到Go"
    echo "请先安装Go: https://go.dev/dl/"
    exit 1
fi

echo "✅ Go版本: $(go version)"
echo ""

# 进入项目目录
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
cd "$SCRIPT_DIR"

echo "📂 当前目录: $SCRIPT_DIR"
echo ""

# 检查auto_explore_tasks.go是否存在
if [ ! -f "auto_explore_tasks.go" ]; then
    echo "❌ 错误：未找到 auto_explore_tasks.go"
    exit 1
fi

echo "🤖 自动探索模式"
echo ""
echo "⚠️  注意事项："
echo "   1. 浏览器将自动打开并执行任务探索"
echo "   2. 程序会自动点击\"去完成\"按钮"
echo "   3. 每个任务会："
echo "      - 自动点击进入任务页面"
echo "      - 保存截图（进入前、进入后）"
echo "      - 保存页面文本内容"
echo "      - 分析关键词和完成标志"
echo "      - 自动返回主页继续下一个"
echo "   4. 探索目标任务："
echo "      - Star一个鸿蒙案例代码仓"
echo "      - 体验AI云原生实践案例"
echo "      - 每周实践一次鸿蒙案例（重点：编译完成检测）"
echo "      - 给AI云原生开发实践中心提Issue"
echo "   5. 所有结果保存在: /tmp/huawei_exploration/"
echo ""
echo "按Enter开始自动探索..."
read

# 运行自动探索程序
echo "▶️  开始执行..."
echo ""

go run auto_explore_tasks.go

echo ""
echo "=================================="
echo "✅ 探索完成"
echo "=================================="
echo ""
echo "📂 查看探索结果:"
echo "   cd /tmp/huawei_exploration"
echo ""
echo "📄 详细日志:"
echo "   cat /tmp/huawei_exploration/exploration.log"
echo ""
echo "📸 查看所有截图:"
echo "   open /tmp/huawei_exploration/"
echo ""
echo "📝 查看页面内容:"
echo "   ls /tmp/huawei_exploration/*_content.txt"
echo ""
