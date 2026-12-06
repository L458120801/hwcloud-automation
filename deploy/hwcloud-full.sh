#!/usr/bin/env bash
# hwcloud 全部任务：周常 + 日常，先周常后日常。
#
# 为什么是「先周常后日常」：
#   周常包括每周Star一个Agent开发实践中心代码仓、每周给Agent开发实践中心代码仓提 Issue、
#   每周实践一次鸿蒙案例、给AI云原生开发实践中心提 Issue；再执行每日 5 项任务。
#   两边都先查成长中心状态、已做的步骤自动跳过，所以一天跑多次也安全。
#
# 设计要点（和 hwcloud-daily.sh / hwcloud-weekly.sh 一致）：
#   1. 故意不加 set -e：周常失败不该拦住日常，日常继续跑。
#      真正的失败靠显式 exit code 记录。
#   2. 不自己做 keepalive：两个子脚本各自先 keepalive --auto-login。
#   3. 日志：本脚本的起止写 all.log；周常细项写 weekly.log，日常细项写 daily.log。
set -uo pipefail

export HWCLOUD_HOME=/opt/hwcloud-demo
export PLAYWRIGHT_DRIVER_PATH=/opt/hwcloud-demo/playwright-driver
export PLAYWRIGHT_BROWSERS_PATH=/opt/hwcloud-demo/browsers
export DISPLAY=:99
export PATH=/opt/hwcloud-demo/go/bin:$PATH

LOG=/opt/hwcloud-demo/logs/all.log
mkdir -p /opt/hwcloud-demo/logs
log() { echo "[$(date '+%Y-%m-%d %H:%M:%S')] $*" >> "$LOG"; }

log "=== 全部任务开始（周常 + 日常）==="
overall=0

if [ ! -x /opt/hwcloud-demo/deploy/hwcloud-weekly.sh ]; then
    log "FATAL: hwcloud-weekly.sh 不存在或不可执行"
    exit 2
fi
if [ ! -x /opt/hwcloud-demo/deploy/hwcloud-daily.sh ]; then
    log "FATAL: hwcloud-daily.sh 不存在或不可执行"
    exit 2
fi

/opt/hwcloud-demo/deploy/hwcloud-weekly.sh
wrc=$?
log "周常结束 rc=$wrc（细项见 weekly.log）"
if [ $wrc -ne 0 ]; then
    overall=1
fi

/opt/hwcloud-demo/deploy/hwcloud-daily.sh
drc=$?
log "日常结束 rc=$drc（细项见 daily.log）"
if [ $drc -ne 0 ]; then
    overall=1
fi

log "=== 全部任务结束 (overall=$overall) ==="
tail -n 500 "$LOG" > "$LOG.tmp" && mv "$LOG.tmp" "$LOG"
exit $overall
