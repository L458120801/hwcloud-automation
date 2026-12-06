#!/bin/bash
# 自动清理运行超过30分钟的僵尸浏览器进程
# 防止浏览器泄漏导致内存耗尽

LOG_FILE="/opt/hwcloud-demo/logs/browser-cleanup.log"
MAX_AGE=30  # 最大运行时间（分钟）

log() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $1" >> "$LOG_FILE"
}

# 检查内存使用情况
MEM_AVAILABLE=$(free -m | awk 'NR==2{print $7}')
log "可用内存: ${MEM_AVAILABLE}MB"

# 如果可用内存低于200MB，强制清理所有浏览器
if [ "$MEM_AVAILABLE" -lt 200 ]; then
    log "警告：内存不足${MEM_AVAILABLE}MB，强制清理所有浏览器进程"
    pkill -9 -f 'chrome-linux64/chrome'
    pkill -9 -f 'camoufox-bin'
    sleep 2
    NEW_MEM=$(free -m | awk 'NR==2{print $7}')
    log "清理后可用内存: ${NEW_MEM}MB"
    exit 0
fi

# 查找运行超过30分钟的浏览器进程
OLD_PROCS=$(ps -eo pid,etime,cmd | grep -E 'chrome-linux64/chrome|camoufox-bin' | grep -v grep | awk -v max=$MAX_AGE '
{
    # 解析运行时间（格式：MM:SS 或 HH:MM:SS 或 DD-HH:MM:SS）
    split($2, time, "[-:]")
    if (length(time) == 4) {
        # DD-HH:MM:SS
        mins = time[1]*24*60 + time[2]*60 + time[3]
    } else if (length(time) == 3) {
        # HH:MM:SS
        mins = time[1]*60 + time[2]
    } else {
        # MM:SS
        mins = time[1]
    }

    if (mins > max) {
        print $1
    }
}')

if [ -n "$OLD_PROCS" ]; then
    log "发现运行超过${MAX_AGE}分钟的浏览器进程："
    echo "$OLD_PROCS" | while read pid; do
        PROC_INFO=$(ps -p $pid -o pid,etime,cmd --no-headers 2>/dev/null)
        if [ -n "$PROC_INFO" ]; then
            log "  PID=$pid TIME=$(echo $PROC_INFO | awk '{print $2}')"
            kill -9 $pid 2>/dev/null && log "  已终止 PID=$pid"
        fi
    done
else
    log "未发现超时的浏览器进程"
fi
