package web

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// SchedulerConfigV2 新版调度器配置，支持多账号独立调度
type SchedulerConfigV2 struct {
	Tasks []TaskConfigV2 `json:"tasks"`
}

// TaskConfigV2 任务配置（daily/weekly/monthly）
type TaskConfigV2 struct {
	Name        string           `json:"name"`        // daily, weekly, monthly
	Description string           `json:"description"` // 任务描述
	Schedules   []ScheduleConfig `json:"schedules"`   // 多个调度时间段
}

// ScheduleConfig 单个调度配置
type ScheduleConfig struct {
	ID       string   `json:"id"`       // 唯一标识
	Time     string   `json:"time"`     // 执行时间 HH:MM
	Weekday  int      `json:"weekday"`  // 周几（1-7，1=Monday），0表示不限
	Day      int      `json:"day"`      // 日期（1-31），0表示不限
	Accounts []string `json:"accounts"` // 账号列表，["all"]表示所有账号
	Enabled  bool     `json:"enabled"`  // 是否启用
}

// SchedulerV2 新版调度器
type SchedulerV2 struct {
	mu         sync.RWMutex
	config     *SchedulerConfigV2
	configPath string
	server     *Server
	ticker     *time.Ticker
	stopCh     chan struct{}
	lastRun    map[string]time.Time // 记录每个schedule最后执行时间
	running    bool
}

// NewSchedulerV2 创建新版调度器
func NewSchedulerV2(server *Server, configPath string) *SchedulerV2 {
	return &SchedulerV2{
		server:     server,
		configPath: configPath,
		lastRun:    make(map[string]time.Time),
		stopCh:     make(chan struct{}),
	}
}

// LoadConfig 加载配置
func (s *SchedulerV2) LoadConfig() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, err := os.Stat(s.configPath); os.IsNotExist(err) {
		s.config = s.defaultConfig()
		return s.saveConfigLocked()
	}

	data, err := os.ReadFile(s.configPath)
	if err != nil {
		return fmt.Errorf("读取配置文件失败: %w", err)
	}

	var config SchedulerConfigV2
	if err := json.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("解析配置文件失败: %w", err)
	}

	s.config = &config
	return nil
}

// SaveConfig 保存配置
func (s *SchedulerV2) SaveConfig() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveConfigLocked()
}

func (s *SchedulerV2) saveConfigLocked() error {
	data, err := json.MarshalIndent(s.config, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}

	dir := filepath.Dir(s.configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建配置目录失败: %w", err)
	}

	if err := os.WriteFile(s.configPath, data, 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}

	return nil
}

// defaultConfig 返回默认配置
func (s *SchedulerV2) defaultConfig() *SchedulerConfigV2 {
	return &SchedulerConfigV2{
		Tasks: []TaskConfigV2{
			{
				Name:        "daily",
				Description: "每日任务",
				Schedules:   []ScheduleConfig{},
			},
			{
				Name:        "weekly",
				Description: "每周任务",
				Schedules:   []ScheduleConfig{},
			},
			{
				Name:        "monthly",
				Description: "每月任务",
				Schedules:   []ScheduleConfig{},
			},
		},
	}
}

// Start 启动调度器
func (s *SchedulerV2) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return fmt.Errorf("调度器已在运行")
	}

	if s.config == nil {
		return fmt.Errorf("配置未加载")
	}

	// 每分钟检查一次
	s.ticker = time.NewTicker(1 * time.Minute)
	s.running = true

	go s.run()

	totalSchedules := 0
	for _, task := range s.config.Tasks {
		totalSchedules += len(task.Schedules)
	}
	log.Printf("[scheduler-v2] 调度器已启动，共 %d 个调度项", totalSchedules)
	return nil
}

// Stop 停止调度器
func (s *SchedulerV2) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return
	}

	close(s.stopCh)
	s.ticker.Stop()
	s.running = false
	log.Println("[scheduler-v2] 调度器已停止")
}

// run 调度器主循环
func (s *SchedulerV2) run() {
	// 立即检查一次
	s.checkAndRun()

	for {
		select {
		case <-s.ticker.C:
			s.checkAndRun()
		case <-s.stopCh:
			return
		}
	}
}

// checkAndRun 检查并运行到期的任务
func (s *SchedulerV2) checkAndRun() {
	s.mu.RLock()
	tasks := make([]TaskConfigV2, len(s.config.Tasks))
	copy(tasks, s.config.Tasks)
	s.mu.RUnlock()

	now := time.Now()
	for _, task := range tasks {
		for _, schedule := range task.Schedules {
			if !schedule.Enabled {
				continue
			}

			if s.shouldRun(schedule, now) {
				go s.executeSchedule(task.Name, schedule, now)
			}
		}
	}
}

// shouldRun 判断调度是否应该运行
func (s *SchedulerV2) shouldRun(schedule ScheduleConfig, now time.Time) bool {
	s.mu.RLock()
	lastRun, exists := s.lastRun[schedule.ID]
	s.mu.RUnlock()

	// 如果从未运行过，或者上次运行时间不在同一分钟，则检查时间
	if !exists || now.Sub(lastRun) >= 1*time.Minute {
		return s.timeMatches(schedule, now)
	}

	return false
}

// timeMatches 检查时间是否匹配
func (s *SchedulerV2) timeMatches(schedule ScheduleConfig, t time.Time) bool {
	// 解析时间 HH:MM
	var hour, minute int
	if _, err := fmt.Sscanf(schedule.Time, "%d:%d", &hour, &minute); err != nil {
		log.Printf("[scheduler-v2] 无效的时间格式: %s", schedule.Time)
		return false
	}

	// 检查时分是否匹配
	if t.Hour() != hour || t.Minute() != minute {
		return false
	}

	// 检查星期几（如果指定）
	if schedule.Weekday > 0 {
		// Go的Weekday: 0=Sunday, 1=Monday, ...
		// 我们的配置: 1=Monday, 7=Sunday
		weekday := int(t.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		if weekday != schedule.Weekday {
			return false
		}
	}

	// 检查日期（如果指定）
	if schedule.Day > 0 && t.Day() != schedule.Day {
		return false
	}

	return true
}

// executeSchedule 执行调度
func (s *SchedulerV2) executeSchedule(taskName string, schedule ScheduleConfig, now time.Time) {
	log.Printf("[scheduler-v2] 开始执行调度: %s (任务=%s, 账号=%v)", schedule.ID, taskName, schedule.Accounts)

	// 记录执行时间
	s.mu.Lock()
	s.lastRun[schedule.ID] = now
	s.mu.Unlock()

	// 判断是执行所有账号还是指定账号
	if len(schedule.Accounts) == 1 && schedule.Accounts[0] == "all" {
		// 执行所有账号
		s.executeTaskForAllAccounts(taskName, schedule.ID)
	} else {
		// 执行指定账号
		s.executeTaskForAccounts(taskName, schedule.Accounts, schedule.ID)
	}
}

// executeTaskForAllAccounts 对所有账号执行任务
func (s *SchedulerV2) executeTaskForAllAccounts(taskName string, scheduleID string) {
	log.Printf("[scheduler-v2] %s: 执行所有账号的 %s 任务", scheduleID, taskName)
	_, err := s.server.startBatchJob(taskName)
	if err != nil {
		log.Printf("[scheduler-v2] %s: 执行失败: %v", scheduleID, err)
	}
}

// executeTaskForAccounts 对指定账号执行任务
func (s *SchedulerV2) executeTaskForAccounts(taskName string, accountIDs []string, scheduleID string) {
	log.Printf("[scheduler-v2] %s: 执行指定账号的 %s 任务: %v", scheduleID, taskName, accountIDs)

	for _, accountID := range accountIDs {
		// 检查账号是否存在
		acc, exists := s.server.store.Get(accountID)
		if !exists {
			log.Printf("[scheduler-v2] %s: 账号 %s 不存在，跳过", scheduleID, accountID)
			continue
		}

		// 为单个账号启动任务
		jobID := fmt.Sprintf("%s-%s-%d", taskName, accountID, time.Now().UnixNano())
		go s.executeTaskForAccount(jobID, taskName, acc.ID, scheduleID)
	}
}

// executeTaskForAccount 对单个账号执行任务（复用现有的任务执行逻辑）
func (s *SchedulerV2) executeTaskForAccount(jobID string, taskName string, accountID string, scheduleID string) {
	// 这里需要调用server中现有的单账号任务执行逻辑
	// 暂时记录日志，实际实现需要调用withAccount等方法
	log.Printf("[scheduler-v2] %s: 执行账号 %s 的任务 %s", scheduleID, accountID, taskName)

	// TODO: 实现单账号任务执行逻辑
	// 可以参考server.go中的handleRunTask实现
}

// GetConfig 获取配置（线程安全）
func (s *SchedulerV2) GetConfig() *SchedulerConfigV2 {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// 返回副本
	config := &SchedulerConfigV2{
		Tasks: make([]TaskConfigV2, len(s.config.Tasks)),
	}
	for i, task := range s.config.Tasks {
		config.Tasks[i] = TaskConfigV2{
			Name:        task.Name,
			Description: task.Description,
			Schedules:   make([]ScheduleConfig, len(task.Schedules)),
		}
		copy(config.Tasks[i].Schedules, task.Schedules)
	}
	return config
}

// UpdateConfig 更新配置
func (s *SchedulerV2) UpdateConfig(config *SchedulerConfigV2) error {
	s.mu.Lock()
	s.config = config
	s.mu.Unlock()

	return s.SaveConfig()
}

// AddSchedule 添加调度
func (s *SchedulerV2) AddSchedule(taskName string, schedule ScheduleConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 生成ID
	if schedule.ID == "" {
		schedule.ID = fmt.Sprintf("%s-%d", taskName, time.Now().UnixNano())
	}

	// 找到对应的任务
	for i := range s.config.Tasks {
		if s.config.Tasks[i].Name == taskName {
			s.config.Tasks[i].Schedules = append(s.config.Tasks[i].Schedules, schedule)
			return s.saveConfigLocked()
		}
	}

	return fmt.Errorf("任务不存在: %s", taskName)
}

// UpdateSchedule 更新调度
func (s *SchedulerV2) UpdateSchedule(taskName string, scheduleID string, newSchedule ScheduleConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.config.Tasks {
		if s.config.Tasks[i].Name == taskName {
			for j := range s.config.Tasks[i].Schedules {
				if s.config.Tasks[i].Schedules[j].ID == scheduleID {
					newSchedule.ID = scheduleID // 保持ID不变
					s.config.Tasks[i].Schedules[j] = newSchedule
					return s.saveConfigLocked()
				}
			}
		}
	}

	return fmt.Errorf("调度不存在: %s/%s", taskName, scheduleID)
}

// DeleteSchedule 删除调度
func (s *SchedulerV2) DeleteSchedule(taskName string, scheduleID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.config.Tasks {
		if s.config.Tasks[i].Name == taskName {
			for j := range s.config.Tasks[i].Schedules {
				if s.config.Tasks[i].Schedules[j].ID == scheduleID {
					// 删除该调度
					s.config.Tasks[i].Schedules = append(
						s.config.Tasks[i].Schedules[:j],
						s.config.Tasks[i].Schedules[j+1:]...,
					)
					return s.saveConfigLocked()
				}
			}
		}
	}

	return fmt.Errorf("调度不存在: %s/%s", taskName, scheduleID)
}

// ToggleSchedule 切换调度启用状态
func (s *SchedulerV2) ToggleSchedule(taskName string, scheduleID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.config.Tasks {
		if s.config.Tasks[i].Name == taskName {
			for j := range s.config.Tasks[i].Schedules {
				if s.config.Tasks[i].Schedules[j].ID == scheduleID {
					s.config.Tasks[i].Schedules[j].Enabled = !s.config.Tasks[i].Schedules[j].Enabled
					return s.saveConfigLocked()
				}
			}
		}
	}

	return fmt.Errorf("调度不存在: %s/%s", taskName, scheduleID)
}

// GetStatus 获取调度器状态
func (s *SchedulerV2) GetStatus() map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]map[string]any, 0, len(s.config.Tasks))
	for _, task := range s.config.Tasks {
		schedules := make([]map[string]any, 0, len(task.Schedules))
		for _, sch := range task.Schedules {
			lastRun, exists := s.lastRun[sch.ID]
			schInfo := map[string]any{
				"id":       sch.ID,
				"time":     sch.Time,
				"weekday":  sch.Weekday,
				"day":      sch.Day,
				"accounts": sch.Accounts,
				"enabled":  sch.Enabled,
			}
			if exists {
				schInfo["last_run"] = lastRun.Format("2006-01-02 15:04:05")
			} else {
				schInfo["last_run"] = "从未运行"
			}
			schedules = append(schedules, schInfo)
		}

		tasks = append(tasks, map[string]any{
			"name":        task.Name,
			"description": task.Description,
			"schedules":   schedules,
		})
	}

	return map[string]any{
		"running": s.running,
		"tasks":   tasks,
	}
}
