package web

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"hwcloud/internal/config"
	"hwcloud/internal/fsutil"
	"hwcloud/internal/huawei"
)

const (
	panelFollowupInterval = time.Minute
	panelFollowupMaxPolls = 10
)

// panelFollowupJob 保存任务完成后的最终通知快照。每日 Star 的待同步状态
// 同时保存在 PendingAccounts 中，用同一轮轮询更新面板状态，避免两套计时器重复通知。
type panelFollowupJob struct {
	ID              string                               `json:"id"`
	Account         string                               `json:"account"`
	Name            string                               `json:"name"`
	Label           string                               `json:"label"`
	Started         time.Time                            `json:"started"`
	Elapsed         time.Duration                        `json:"elapsed"`
	BaseResult      map[string]any                       `json:"base_result"`
	ErrMsg          string                               `json:"error,omitempty"`
	TaskTags        map[string][]string                  `json:"task_tags"`
	PendingAccounts []string                             `json:"pending_accounts,omitempty"`
	StartSnapshots  map[string]panelAccountStartSnapshot `json:"start_snapshots,omitempty"`
}

// panelFollowupGroup 按任务类型合并面板任务的轮询。重复任务会重置 10 次
// 轮询窗口；账号/task_tag 按并集检查。每个任务仍各自发送一封最终通知。
type panelFollowupGroup struct {
	Revision     uint64                                  `json:"revision"`
	Attempt      int                                     `json:"attempt"`
	NextAt       time.Time                               `json:"next_at"`
	Accounts     map[string][]string                     `json:"accounts"`
	Jobs         []panelFollowupJob                      `json:"jobs"`
	LatestPoints map[string]panelPointsSnapshot          `json:"latest_points,omitempty"`
	LatestTasks  map[string]map[string]panelTaskSnapshot `json:"latest_tasks,omitempty"`
}

type panelPointsSnapshot struct {
	Points int       `json:"points"`
	Known  bool      `json:"known"`
	Fresh  bool      `json:"fresh"`
	At     time.Time `json:"at,omitempty"`
}

type panelTaskSnapshot struct {
	Title        string    `json:"title,omitempty"`
	Done         bool      `json:"done"`
	StatusKnown  bool      `json:"status_known"`
	RewardPoints int       `json:"reward_points"`
	PointsKnown  bool      `json:"points_known"`
	At           time.Time `json:"at,omitempty"`
}

type panelAccountStartSnapshot struct {
	Points      panelPointsSnapshot          `json:"points"`
	Tasks       map[string]panelTaskSnapshot `json:"tasks"`
	StatusError string                       `json:"status_error,omitempty"`
	AllDone     bool                         `json:"all_done"`
}

type panelTaskMailReport struct {
	AccountLabel string
	TaskName     string
	Status       string
	RewardPoints int
	PointsKnown  bool
}

type legacyDailyPendingGroup struct {
	Revision uint64           `json:"revision"`
	DueAt    time.Time        `json:"due_at"`
	Accounts []string         `json:"accounts"`
	Jobs     []legacyDailyJob `json:"jobs"`
}

type legacyDailyJob struct {
	ID              string         `json:"id"`
	Account         string         `json:"account"`
	Name            string         `json:"name"`
	Label           string         `json:"label"`
	Started         time.Time      `json:"started"`
	Elapsed         time.Duration  `json:"elapsed"`
	BaseResult      map[string]any `json:"base_result"`
	ErrMsg          string         `json:"error,omitempty"`
	PendingAccounts []string       `json:"pending_accounts,omitempty"`
}

type panelTaskPollResult struct {
	Done         map[string]map[string]bool
	Tasks        map[string]map[string]panelTaskSnapshot
	Points       map[string]panelPointsSnapshot
	TaskErrors   map[string]string
	PointsErrors map[string]string
}

type batchJobAccountResult struct {
	ID      string           `json:"id"`
	Remark  string           `json:"remark,omitempty"`
	OK      bool             `json:"ok"`
	Pending bool             `json:"pending,omitempty"`
	Msg     string           `json:"msg"`
	Steps   []map[string]any `json:"steps,omitempty"`
}

func panelFollowupPath() string {
	return filepath.Join(config.Root(), "state", "panel_task_followups.json")
}

func legacyDailyPendingPath() string {
	return filepath.Join(config.Root(), "state", "daily_pending.json")
}

func panelTaskTags(name string) []string {
	switch name {
	case "daily":
		return []string{
			huawei.TagDailyLogin,
			huawei.TagDevSpace,
			huawei.TagHMDailyCaseView,
			huawei.TagHMStarCaseRepo,
			huawei.TagAIDevDailyCaseView,
		}
	case "weekly":
		return []string{
			huawei.TagIssuePracticeRepo,
			huawei.TagStarPracticeRepo,
			huawei.TagHMWeeklyCase,
			huawei.TagAIDevWeeklyIssue,
		}
	case "grape":
		return []string{huawei.TagGrapeOpenSource}
	case "cloud-practice":
		return []string{huawei.TagHMWeeklyCase}
	case "gallery-publish":
		return []string{huawei.TagPublishGallery}
	case "harmony-star-run":
		return []string{huawei.TagHMStarCaseRepo}
	default:
		return nil
	}
}

func panelTaskTagsForNotify(s *Server, n *jobNotify) map[string][]string {
	tags := panelTaskTags(n.Name)
	if len(tags) == 0 {
		return nil
	}
	if n.Account != batchAllID {
		if n.Account == "" {
			return nil
		}
		return map[string][]string{n.Account: append([]string(nil), tags...)}
	}
	accounts := jobNotifyAccountIDs(s, n)
	if len(accounts) == 0 {
		return nil
	}
	result := make(map[string][]string, len(accounts))
	for _, accountID := range accounts {
		result[accountID] = append([]string(nil), tags...)
	}
	return result
}

func (s *Server) enqueuePanelFollowup(n *jobNotify, pendingAccounts []string) {
	if n == nil || n.JobID == "" {
		return
	}
	tags := panelTaskTagsForNotify(s, n)
	if len(tags) == 0 {
		return
	}
	job := panelFollowupJob{
		ID: n.JobID, Account: n.Account, Name: n.Name, Label: n.Label,
		Started: time.Now().Add(-n.Elapsed), Elapsed: n.Elapsed,
		BaseResult: cloneJSONMap(n.Result), ErrMsg: n.ErrMsg,
		TaskTags: tags, PendingAccounts: append([]string(nil), pendingAccounts...),
		StartSnapshots: clonePanelStartSnapshots(n.StartSnapshots),
	}
	key := n.Name

	s.followupMu.Lock()
	if s.followups == nil {
		s.followups = map[string]*panelFollowupGroup{}
	}
	group := s.followups[key]
	if group == nil {
		group = &panelFollowupGroup{Accounts: map[string][]string{}}
		s.followups[key] = group
	}
	if group.Accounts == nil {
		group.Accounts = map[string][]string{}
	}
	if group.LatestPoints == nil {
		group.LatestPoints = map[string]panelPointsSnapshot{}
	}
	if group.LatestTasks == nil {
		group.LatestTasks = map[string]map[string]panelTaskSnapshot{}
	}
	for accountID, accountTags := range tags {
		group.Accounts[accountID] = appendUniqueStrings(group.Accounts[accountID], accountTags...)
		if snap, ok := job.StartSnapshots[accountID]; ok {
			if _, exists := group.LatestPoints[accountID]; !exists && snap.Points.Known {
				group.LatestPoints[accountID] = snap.Points
			}
			if group.LatestTasks[accountID] == nil {
				group.LatestTasks[accountID] = map[string]panelTaskSnapshot{}
			}
			for tag, task := range snap.Tasks {
				if _, exists := group.LatestTasks[accountID][tag]; !exists {
					group.LatestTasks[accountID][tag] = task
				}
			}
		}
	}
	group.Jobs = upsertPanelFollowupJob(group.Jobs, job)
	group.Attempt = 0
	group.Revision++
	group.NextAt = time.Now().Add(panelFollowupInterval)
	revision, nextAt := group.Revision, group.NextAt
	if err := s.persistPanelFollowupsLocked(); err != nil {
		svcLog("[email] 持久化面板任务积分复核队列失败: %v", err)
	}
	s.followupMu.Unlock()
	s.setJobFollowup(n.JobID, true)
	s.schedulePanelFollowup(key, revision, nextAt)
	svcLog("[email] %s 已排入积分/任务状态复核，每分钟查询，最多 10 次", n.Label)
}

func upsertPanelFollowupJob(jobs []panelFollowupJob, job panelFollowupJob) []panelFollowupJob {
	for i := range jobs {
		if jobs[i].ID == job.ID {
			jobs[i] = job
			return jobs
		}
	}
	return append(jobs, job)
}

func (s *Server) setJobFollowup(jobID string, following bool) {
	s.jobMu.Lock()
	if job := s.jobs[jobID]; job != nil {
		job.Followup = following
	}
	s.jobMu.Unlock()
}

func (s *Server) persistPanelFollowupsLocked() error {
	if len(s.followups) == 0 {
		if err := os.Remove(panelFollowupPath()); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	raw, err := json.MarshalIndent(s.followups, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(panelFollowupPath(), raw, 0o600)
}

func (s *Server) schedulePanelFollowup(key string, revision uint64, nextAt time.Time) {
	delay := time.Until(nextAt)
	if delay < 0 {
		delay = 0
	}
	time.AfterFunc(delay, func() {
		s.runPanelFollowupPoll(key, revision)
	})
}

func (s *Server) runPanelFollowupPoll(key string, revision uint64) {
	s.followupMu.Lock()
	group := s.followups[key]
	if group == nil || group.Revision != revision {
		s.followupMu.Unlock()
		return
	}
	snapshotGroup := clonePanelFollowupGroup(group)
	s.followupMu.Unlock()

	poll := s.pollPanelTaskStatuses(snapshotGroup.Accounts, snapshotGroup.LatestTasks)

	s.followupMu.Lock()
	group = s.followups[key]
	if group == nil || group.Revision != revision {
		s.followupMu.Unlock()
		return
	}
	mergePanelPollIntoGroup(group, poll)
	group.Attempt++
	allDone := panelTagsComplete(group.Accounts, group.LatestTasks)
	mergedGroup := clonePanelFollowupGroup(group)
	mergedPoll := panelPollWithLatestTasks(mergedGroup, poll)
	final := allDone || group.Attempt >= panelFollowupMaxPolls
	if !final {
		group.NextAt = time.Now().Add(panelFollowupInterval)
		attempt := group.Attempt
		nextRevision, nextAt := group.Revision, group.NextAt
		if err := s.persistPanelFollowupsLocked(); err != nil {
			svcLog("[email] 更新积分复核进度失败: %v", err)
		}
		s.followupMu.Unlock()
		s.resolvePendingStarJobs(mergedGroup, mergedPoll, false)
		svcLog("[email] %s 积分/任务状态复核第 %d/10 次，全部完成=%v", key, attempt, allDone)
		s.schedulePanelFollowup(key, nextRevision, nextAt)
		return
	}

	finalGroup := clonePanelFollowupGroup(group)
	delete(s.followups, key)
	if err := s.persistPanelFollowupsLocked(); err != nil {
		svcLog("[email] 清理积分复核队列失败: %v", err)
	}
	s.followupMu.Unlock()

	finalPoll := panelPollWithLatestTasks(finalGroup, poll)
	s.resolvePendingStarJobs(finalGroup, finalPoll, true)
	s.finishPanelFollowupGroup(finalGroup, poll)
}

func (s *Server) pollPanelTaskStatuses(accounts map[string][]string, latestTasks map[string]map[string]panelTaskSnapshot) panelTaskPollResult {
	result := panelTaskPollResult{
		Done:         make(map[string]map[string]bool, len(accounts)),
		Tasks:        make(map[string]map[string]panelTaskSnapshot, len(accounts)),
		Points:       make(map[string]panelPointsSnapshot, len(accounts)),
		TaskErrors:   make(map[string]string),
		PointsErrors: make(map[string]string),
	}
	tagsToQuery := panelTaskTagsNeedingStatus(accounts, latestTasks)
	for accountID := range accounts {
		points, pointsOK := refreshAccountBeans(accountID)
		if pointsOK {
			result.Points[accountID] = panelPointsSnapshot{Points: points, Known: true, Fresh: true, At: time.Now()}
		} else {
			result.PointsErrors[accountID] = "积分读取失败，使用最近缓存"
			if cached, ok := cachedPointsEntry(accountID); ok {
				result.Points[accountID] = panelPointsSnapshot{Points: cached.Points, Known: true, Fresh: false, At: cached.At}
			}
		}

		// Points keep refreshing for every account, but PersonalTasks is only
		// requested while this account still has a tracked tag to confirm.
		activeTags := tagsToQuery[accountID]
		if len(activeTags) == 0 {
			continue
		}
		stateDir := filepath.Join(config.Root(), "accounts", accountID, "state")
		session, err := huawei.NewGrowSessionForAccount(stateDir)
		if err != nil {
			result.TaskErrors[accountID] = "成长中心会话不可用"
			continue
		}
		tasks, err := session.PersonalTasks()
		if err != nil {
			result.TaskErrors[accountID] = "读取个人任务状态失败"
			continue
		}
		byTag := make(map[string]huawei.GrowTask, len(tasks))
		for _, task := range tasks {
			byTag[task.TaskTag] = task
		}
		accountDone := make(map[string]bool, len(activeTags))
		accountTasks := make(map[string]panelTaskSnapshot, len(activeTags))
		var missing []string
		for _, tag := range activeTags {
			task, exists := byTag[tag]
			if !exists {
				missing = append(missing, tag)
				continue
			}
			snapshot := panelTaskSnapshot{
				Title: task.Title, RewardPoints: task.Points, PointsKnown: true,
				StatusKnown: task.IsFinish != nil,
				At:          time.Now(),
			}
			if task.IsFinish != nil {
				snapshot.Done = task.Finished()
				accountDone[tag] = snapshot.Done
			} else {
				missing = append(missing, tag)
			}
			accountTasks[tag] = snapshot
		}
		result.Done[accountID] = accountDone
		result.Tasks[accountID] = accountTasks
		if len(missing) > 0 {
			result.TaskErrors[accountID] = "个人任务列表缺少状态：" + strings.Join(missing, ", ")
		}
	}
	return result
}

func capturePanelStartSnapshot(accountID, name string) panelAccountStartSnapshot {
	tags := panelTaskTags(name)
	snapshot := panelAccountStartSnapshot{Tasks: map[string]panelTaskSnapshot{}}
	if points, ok := refreshAccountBeans(accountID); ok {
		snapshot.Points = panelPointsSnapshot{Points: points, Known: true, Fresh: true, At: time.Now()}
	} else if cached, ok := cachedPointsEntry(accountID); ok {
		snapshot.Points = panelPointsSnapshot{Points: cached.Points, Known: true, Fresh: false, At: cached.At}
	}

	stateDir := filepath.Join(config.Root(), "accounts", accountID, "state")
	session, err := huawei.NewGrowSessionForAccount(stateDir)
	if err != nil {
		snapshot.StatusError = "成长中心会话不可用"
		return snapshot
	}
	tasks, err := session.PersonalTasks()
	if err != nil {
		snapshot.StatusError = "读取个人任务状态失败：" + err.Error()
		return snapshot
	}
	byTag := make(map[string]huawei.GrowTask, len(tasks))
	for _, task := range tasks {
		byTag[task.TaskTag] = task
	}
	snapshot.AllDone = len(tags) > 0
	var missing []string
	for _, tag := range tags {
		task, exists := byTag[tag]
		if !exists {
			missing = append(missing, tag)
			snapshot.AllDone = false
			continue
		}
		item := panelTaskSnapshot{
			Title: task.Title, RewardPoints: task.Points, PointsKnown: true,
			StatusKnown: task.IsFinish != nil,
			At:          time.Now(),
		}
		if task.IsFinish != nil {
			item.Done = task.Finished()
		} else {
			missing = append(missing, tag)
		}
		if !item.StatusKnown || !item.Done {
			snapshot.AllDone = false
		}
		snapshot.Tasks[tag] = item
	}
	if len(missing) > 0 {
		snapshot.StatusError = "个人任务列表缺少状态：" + strings.Join(missing, ", ")
	}
	return snapshot
}

func cachedPanelPoints(accountID string) panelPointsSnapshot {
	if cached, ok := cachedPointsEntry(accountID); ok {
		return panelPointsSnapshot{Points: cached.Points, Known: true, Fresh: false, At: cached.At}
	}
	return panelPointsSnapshot{}
}

func mergePanelPollIntoGroup(group *panelFollowupGroup, poll panelTaskPollResult) {
	if group.LatestPoints == nil {
		group.LatestPoints = map[string]panelPointsSnapshot{}
	}
	if group.LatestTasks == nil {
		group.LatestTasks = map[string]map[string]panelTaskSnapshot{}
	}
	for accountID, points := range poll.Points {
		if points.Known {
			group.LatestPoints[accountID] = points
		}
	}
	for accountID, tasks := range poll.Tasks {
		if group.LatestTasks[accountID] == nil {
			group.LatestTasks[accountID] = map[string]panelTaskSnapshot{}
		}
		for tag, task := range tasks {
			if previous, exists := group.LatestTasks[accountID][tag]; exists {
				if previous.StatusKnown && previous.Done && (!task.StatusKnown || !task.Done) {
					// Completion is monotonic during one follow-up window. A later
					// transient/stale read must not downgrade a confirmed completion.
					task.Done = true
					task.StatusKnown = true
					task.At = previous.At
				} else if !task.StatusKnown {
					task.Done = previous.Done
					task.StatusKnown = previous.StatusKnown
					task.At = previous.At
				}
			}
			group.LatestTasks[accountID][tag] = task
		}
	}
}

func panelTaskTagsNeedingStatus(accounts map[string][]string, latestTasks map[string]map[string]panelTaskSnapshot) map[string][]string {
	active := make(map[string][]string, len(accounts))
	for accountID, tags := range accounts {
		for _, tag := range tags {
			task, exists := latestTasks[accountID][tag]
			if !exists || !task.StatusKnown || !task.Done {
				active[accountID] = append(active[accountID], tag)
			}
		}
	}
	return active
}

func panelPollWithLatestTasks(group *panelFollowupGroup, poll panelTaskPollResult) panelTaskPollResult {
	merged := panelTaskPollResult{
		Done:         make(map[string]map[string]bool, len(poll.Done)),
		Tasks:        make(map[string]map[string]panelTaskSnapshot, len(poll.Tasks)),
		Points:       poll.Points,
		TaskErrors:   poll.TaskErrors,
		PointsErrors: poll.PointsErrors,
	}
	for accountID, tasks := range poll.Done {
		merged.Done[accountID] = make(map[string]bool, len(tasks))
		for tag, done := range tasks {
			merged.Done[accountID][tag] = done
		}
	}
	for accountID, tasks := range poll.Tasks {
		merged.Tasks[accountID] = make(map[string]panelTaskSnapshot, len(tasks))
		for tag, task := range tasks {
			merged.Tasks[accountID][tag] = task
		}
	}
	if group == nil {
		return merged
	}
	for accountID, tasks := range group.LatestTasks {
		if merged.Done[accountID] == nil {
			merged.Done[accountID] = map[string]bool{}
		}
		if merged.Tasks[accountID] == nil {
			merged.Tasks[accountID] = map[string]panelTaskSnapshot{}
		}
		for tag, task := range tasks {
			merged.Tasks[accountID][tag] = task
			if task.StatusKnown {
				merged.Done[accountID][tag] = task.Done
			} else {
				delete(merged.Done[accountID], tag)
			}
		}
	}
	return merged
}

func clonePanelStartSnapshots(in map[string]panelAccountStartSnapshot) map[string]panelAccountStartSnapshot {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]panelAccountStartSnapshot, len(in))
	for accountID, snap := range in {
		copy := snap
		copy.Tasks = make(map[string]panelTaskSnapshot, len(snap.Tasks))
		for tag, task := range snap.Tasks {
			copy.Tasks[tag] = task
		}
		out[accountID] = copy
	}
	return out
}

func (s *Server) setJobStartSnapshots(jobID string, snapshots map[string]panelAccountStartSnapshot) {
	s.jobMu.Lock()
	if job := s.jobs[jobID]; job != nil {
		job.StartSnapshots = clonePanelStartSnapshots(snapshots)
	}
	s.jobMu.Unlock()
}

func panelStartPointLines(s *Server, n *jobNotify) []beanLine {
	if n == nil || len(n.StartSnapshots) == 0 {
		return nil
	}
	lines := make([]beanLine, 0, len(n.StartSnapshots))
	for _, accountID := range jobNotifyAccountIDs(s, n) {
		snapshot, ok := n.StartSnapshots[accountID]
		label := accountLabelForNotify(s, accountID)
		lines = append(lines, beanLine{Label: label, Beans: snapshot.Points.Points, OK: ok && snapshot.Points.Known})
	}
	return lines
}

func panelStartPointCaption(snapshots map[string]panelAccountStartSnapshot) string {
	for _, snapshot := range snapshots {
		if !snapshot.Points.Known || !snapshot.Points.Fresh {
			return "任务开始前总积分（读取失败的账号使用最近缓存或显示未知）"
		}
	}
	return "任务开始前总积分"
}

func panelTagsComplete(accounts map[string][]string, latestTasks map[string]map[string]panelTaskSnapshot) bool {
	if len(accounts) == 0 {
		return false
	}
	for accountID, tags := range accounts {
		for _, tag := range tags {
			task, exists := latestTasks[accountID][tag]
			if !exists || !task.StatusKnown || !task.Done {
				return false
			}
		}
	}
	return true
}

func (s *Server) resolvePendingStarJobs(group *panelFollowupGroup, poll panelTaskPollResult, final bool) {
	if group == nil {
		return
	}
	for _, item := range group.Jobs {
		if len(item.PendingAccounts) == 0 {
			continue
		}
		starDone := make(map[string]bool, len(item.PendingAccounts))
		allStarDone := true
		for _, accountID := range item.PendingAccounts {
			starDone[accountID] = poll.Done[accountID][huawei.TagHMStarCaseRepo]
			if !starDone[accountID] {
				allStarDone = false
			}
		}
		if !allStarDone && !final {
			continue
		}

		resolved := resolvePendingDailyResult(item.BaseResult, item.PendingAccounts, starDone)
		unresolved := pendingAccountsNotDone(item.PendingAccounts, starDone)
		if len(unresolved) > 0 && final {
			resolved["verification_error"] = true
			resolved["msg"] = appendResultMessage(resolved["msg"], "最多 10 次复核后仍未确认 Star 完成："+strings.Join(unresolved, ", "))
			for _, accountID := range unresolved {
				if poll.TaskErrors[accountID] != "" {
					resolved["msg"] = appendResultMessage(resolved["msg"], poll.TaskErrors[accountID])
				}
			}
		}
		s.jobMu.Lock()
		if job := s.jobs[item.ID]; job != nil {
			job.Pending = false
			job.Result = resolved
			if ok, _ := resolved["ok"].(bool); ok {
				job.Step = "已完成"
			} else if len(unresolved) > 0 {
				job.Step = "未完成"
			} else {
				job.Step = "已完成"
			}
		}
		s.jobMu.Unlock()
	}
}

func (s *Server) finishPanelFollowupGroup(group *panelFollowupGroup, poll panelTaskPollResult) {
	if group == nil || len(group.Jobs) == 0 {
		return
	}
	poll = panelPollWithLatestTasks(group, poll)
	allDone := panelTagsComplete(group.Accounts, group.LatestTasks)
	for _, item := range group.Jobs {
		result := resolvePanelFollowupResult(item, poll)
		unresolved := unresolvedPanelTags(item.TaskTags, poll)
		if len(unresolved) > 0 {
			result["ok"] = false
			result["pending"] = false
			result["task_status_incomplete"] = true
			result["msg"] = appendResultMessage(result["msg"], "最多 10 次查询后仍未完成的任务状态："+strings.Join(unresolved, "; "))
		}
		if !allDone && len(unresolved) == 0 {
			result["msg"] = appendResultMessage(result["msg"], "状态轮询达到上限")
		}
		for accountID, message := range poll.PointsErrors {
			if _, watched := item.TaskTags[accountID]; watched {
				result["points_refresh_warning"] = true
				result["msg"] = appendResultMessage(result["msg"], accountID+"："+message)
			}
		}
		for accountID, message := range poll.TaskErrors {
			if _, watched := item.TaskTags[accountID]; watched {
				result["verification_error"] = true
				result["msg"] = appendResultMessage(result["msg"], accountID+"："+message)
			}
		}

		s.jobMu.Lock()
		if job := s.jobs[item.ID]; job != nil {
			job.Followup = false
			job.Result = result
			if job.Pending {
				job.Pending = false
				if ok, _ := result["ok"].(bool); ok {
					job.Step = "已完成"
				} else {
					job.Step = "核验失败"
				}
			}
		}
		s.jobMu.Unlock()

		n := &jobNotify{
			JobID: item.ID, Name: item.Name, Label: item.Label, Account: item.Account,
			Result: result, ErrMsg: item.ErrMsg, Elapsed: item.Elapsed,
			FinalReview: true,
		}
		if allDone {
			n.ErrMsg = ""
		}
		n.PointSnapshot, n.PointCaption = panelFinalPointLines(s, item, group)
		n.TaskReports = panelFinalTaskReports(s, item, group, poll)
		s.notifyJobDone(n)
	}
	if allDone {
		svcLog("[email] %s 本轮 task_tag 全部完成，提前结束积分复核（第 %d 次）", group.Jobs[0].Name, group.Attempt)
	} else {
		svcLog("[email] %s 积分复核达到 10 次上限，发送最终结果", group.Jobs[0].Name)
	}
}

func panelFinalPointLines(s *Server, item panelFollowupJob, group *panelFollowupGroup) ([]beanLine, string) {
	lines := make([]beanLine, 0, len(item.TaskTags))
	caption := "任务结束后总积分"
	stale := false
	accounts := make([]string, 0, len(item.TaskTags))
	for accountID := range item.TaskTags {
		accounts = append(accounts, accountID)
	}
	sort.Strings(accounts)
	for _, accountID := range accounts {
		point, known := group.LatestPoints[accountID]
		if !known || !point.Known {
			point = item.StartSnapshots[accountID].Points
			stale = true
		} else if point.At.Before(item.Started.Add(item.Elapsed)) {
			// 还没有任何成功的结束后刷新；使用任务开始时的积分基线。
			point = item.StartSnapshots[accountID].Points
			stale = true
		}
		if !point.Fresh {
			stale = true
		}
		lines = append(lines, beanLine{
			Label: accountLabelForNotify(s, accountID), Beans: point.Points, OK: point.Known,
		})
	}
	if stale {
		caption += "（使用最近已知/开始前积分，刷新失败）"
	}
	return lines, caption
}

func panelFinalTaskReports(s *Server, item panelFollowupJob, group *panelFollowupGroup, poll panelTaskPollResult) []panelTaskMailReport {
	reports := make([]panelTaskMailReport, 0)
	accounts := make([]string, 0, len(item.TaskTags))
	for accountID := range item.TaskTags {
		accounts = append(accounts, accountID)
	}
	sort.Strings(accounts)
	finishedAt := item.Started.Add(item.Elapsed)
	for _, accountID := range accounts {
		tags := item.TaskTags[accountID]
		accountLabel := accountLabelForNotify(s, accountID)
		for _, tag := range tags {
			task, known := group.LatestTasks[accountID][tag]
			if !known {
				task = item.StartSnapshots[accountID].Tasks[tag]
			}
			stale := !task.At.After(finishedAt)
			title := strings.TrimSpace(task.Title)
			if title == "" {
				title = huawei.GrowTagTitle(tag)
			}
			status := "未知（未获取到状态）"
			if done, statusKnown := poll.Done[accountID][tag]; statusKnown {
				if done {
					status = "已完成"
				} else {
					status = "未完成"
				}
				if stale {
					status += "（最近已知状态）"
				} else if poll.TaskErrors[accountID] != "" {
					status += "（最近成功查询）"
				}
			} else if poll.TaskErrors[accountID] != "" {
				status = "未知（查询失败）"
			}
			reports = append(reports, panelTaskMailReport{
				AccountLabel: accountLabel, TaskName: title, Status: status,
				RewardPoints: task.RewardPoints, PointsKnown: task.PointsKnown,
			})
		}
	}
	return reports
}

func resolvePanelFollowupResult(item panelFollowupJob, poll panelTaskPollResult) map[string]any {
	result := cloneJSONMap(item.BaseResult)
	if result == nil {
		result = map[string]any{}
	}
	if accounts, ok := mapSlice(result["accounts"]); ok {
		okCount, pendingCount, failCount := 0, 0, 0
		var lines []string
		for _, account := range accounts {
			accountID, _ := account["id"].(string)
			resolvePanelSteps(account, item.TaskTags[accountID], accountID, poll)
			if steps, ok := mapSlice(account["steps"]); ok {
				summary := summarizeSteps(taskLabel(item.Name), steps)
				account["steps"] = steps
				account["ok"] = summary["ok"]
				account["pending"] = summary["pending"]
				account["msg"] = summary["msg"]
			}
			accountOK, _ := account["ok"].(bool)
			pending, _ := account["pending"].(bool)
			accountMsg, _ := account["msg"].(string)
			remark, _ := account["remark"].(string)
			label := remark
			if label == "" {
				label = accountID
			}
			mark := "✗"
			if accountOK {
				okCount++
				mark = "✓"
			} else if pending {
				pendingCount++
				mark = "⏳"
			} else {
				failCount++
			}
			lines = append(lines, mark+" "+label+"："+accountMsg)
		}
		result["accounts"] = accounts
		result["lines"] = lines
		result["ok"] = failCount == 0 && pendingCount == 0
		result["pending"] = pendingCount > 0
		result["msg"] = fmt.Sprintf("%s：成功 %d，待同步 %d，失败 %d", item.Label, okCount, pendingCount, failCount)
	} else if steps, ok := mapSlice(result["steps"]); ok {
		resolvePanelSteps(result, item.TaskTags[item.Account], item.Account, poll)
		steps, _ = mapSlice(result["steps"])
		summary := summarizeSteps(item.Label, steps)
		for key, value := range summary {
			result[key] = value
		}
	}
	result["pending"] = false
	return result
}

func resolvePanelSteps(container map[string]any, tags []string, accountID string, poll panelTaskPollResult) {
	steps, ok := mapSlice(container["steps"])
	if !ok {
		return
	}
	tagByTitle := make(map[string]string, len(tags))
	for _, tag := range tags {
		tagByTitle[huawei.GrowTagTitle(tag)] = tag
	}
	for _, step := range steps {
		name, _ := step["name"].(string)
		tag := tagByTitle[name]
		if tag == "" {
			continue
		}
		wasPending, _ := step["pending"].(bool)
		done, exists := poll.Done[accountID][tag]
		if !exists {
			if wasPending {
				step["pending"] = false
				step["ok"] = false
				step["msg"] = "成长中心状态查询失败，无法确认"
				step["verification_error"] = true
				if detail, ok := step["detail"].(map[string]any); ok {
					detail["pending_sync"] = false
					detail["completed"] = false
					step["detail"] = detail
				}
			}
			continue
		}
		step["ok"] = done
		step["pending"] = false
		if done {
			step["msg"] = "成长中心已确认完成"
		} else if msg, _ := step["msg"].(string); msg == "" {
			step["msg"] = "成长中心仍显示未完成"
		}
		if detail, ok := step["detail"].(map[string]any); ok && wasPending {
			detail["pending_sync"] = false
			detail["completed"] = done
			step["detail"] = detail
		}
	}
	container["steps"] = steps
}

func starStatuses(accounts []string, poll panelTaskPollResult) map[string]bool {
	statuses := make(map[string]bool, len(accounts))
	for _, accountID := range accounts {
		statuses[accountID] = poll.Done[accountID][huawei.TagHMStarCaseRepo]
	}
	return statuses
}

func unresolvedPanelTags(tagsByAccount map[string][]string, poll panelTaskPollResult) []string {
	var unresolved []string
	for accountID, tags := range tagsByAccount {
		for _, tag := range tags {
			if !poll.Done[accountID][tag] {
				entry := accountID + "/" + tag
				if poll.TaskErrors[accountID] != "" {
					entry += "（查询失败）"
				}
				unresolved = append(unresolved, entry)
			}
		}
	}
	return unresolved
}

func clonePanelFollowupGroup(group *panelFollowupGroup) *panelFollowupGroup {
	if group == nil {
		return nil
	}
	raw, err := json.Marshal(group)
	if err != nil {
		return nil
	}
	var copy panelFollowupGroup
	if json.Unmarshal(raw, &copy) != nil {
		return nil
	}
	return &copy
}

func removePanelResultStep(result map[string]any, title string) map[string]any {
	if result == nil {
		return nil
	}
	if steps, ok := mapSlice(result["steps"]); ok {
		result["steps"] = stepsWithoutTask(steps, title)
	}
	if accounts, ok := mapSlice(result["accounts"]); ok {
		for _, account := range accounts {
			if steps, ok := mapSlice(account["steps"]); ok {
				account["steps"] = stepsWithoutTask(steps, title)
			}
		}
		result["accounts"] = accounts
	}
	return result
}

func stepsWithoutTask(steps []map[string]any, title string) []map[string]any {
	filtered := steps[:0]
	for _, step := range steps {
		if name, _ := step["name"].(string); name != title {
			filtered = append(filtered, step)
		}
	}
	return filtered
}

func (s *Server) resumePanelFollowups() {
	groups := map[string]*panelFollowupGroup{}
	if raw, err := os.ReadFile(panelFollowupPath()); err == nil {
		if err := json.Unmarshal(raw, &groups); err != nil {
			svcLog("[email] 面板任务积分复核队列损坏，尝试迁移旧每日 Star 队列")
			groups = map[string]*panelFollowupGroup{}
		}
	}
	if len(groups) == 0 {
		if legacy, ok := loadLegacyDailyFollowup(); ok {
			groups["daily"] = legacy
			if err := savePanelFollowupGroups(groups); err != nil {
				svcLog("[email] 迁移旧每日 Star 复核队列失败: %v", err)
			} else {
				_ = os.Remove(legacyDailyPendingPath())
				svcLog("[email] 已迁移旧每日 Star 复核队列")
			}
		}
	}
	for key, group := range groups {
		if group == nil || len(group.Jobs) == 0 {
			delete(groups, key)
			continue
		}
		group.Accounts = map[string][]string{}
		for jobIndex := range group.Jobs {
			job := &group.Jobs[jobIndex]
			if job.Name == "weekly" {
				for accountID, tags := range job.TaskTags {
					filtered := tags[:0]
					for _, tag := range tags {
						if tag != huawei.TagGrapeOpenSource {
							filtered = append(filtered, tag)
						}
					}
					job.TaskTags[accountID] = filtered
				}
				job.BaseResult = removePanelResultStep(job.BaseResult, huawei.GrowTagTitle(huawei.TagGrapeOpenSource))
			}
			for accountID, tags := range job.TaskTags {
				group.Accounts[accountID] = appendUniqueStrings(group.Accounts[accountID], tags...)
			}
		}
		if len(group.Accounts) == 0 {
			delete(groups, key)
		}
	}
	if len(groups) == 0 {
		return
	}

	s.followupMu.Lock()
	s.followups = groups
	s.followupMu.Unlock()

	s.jobMu.Lock()
	for _, group := range groups {
		for _, item := range group.Jobs {
			if _, exists := s.jobs[item.ID]; exists {
				continue
			}
			result := cloneJSONMap(item.BaseResult)
			pending := len(item.PendingAccounts) > 0 || resultPending(item.BaseResult)
			if pending {
				result = makePendingVisibleResult(result, "等待成长中心任务状态复核")
			}
			step := "已完成"
			if pending {
				step = "待同步复核"
			}
			s.jobs[item.ID] = &jobState{
				ID: item.ID, Account: item.Account, Name: item.Name, Label: item.Label,
				Pending: pending, Followup: true, Step: step, Result: result,
				Started: item.Started, Ended: item.Started.Add(item.Elapsed),
			}
		}
	}
	s.jobMu.Unlock()

	for key, group := range groups {
		if group.NextAt.IsZero() {
			group.NextAt = time.Now().Add(panelFollowupInterval)
		}
		svcLog("[email] 恢复 %s 积分复核（第 %d/10 次，预计 %s）", key, group.Attempt+1, group.NextAt.Format("15:04:05"))
		s.schedulePanelFollowup(key, group.Revision, group.NextAt)
	}
}

// finishDailyJob 保留每日 Star 的专有待复核 UI；普通日常任务仍走 finishJob。
func (s *Server) finishDailyJob(jobID string, result map[string]any, errMsg string, pendingAccounts []string) {
	if !resultPending(result) {
		s.finishJob(jobID, result, errMsg)
		return
	}
	s.jobMu.Lock()
	job := s.jobs[jobID]
	if job == nil {
		s.jobMu.Unlock()
		return
	}
	jobCopy := *job
	job.Running = false
	job.Pending = true
	job.Result = makePendingVisibleResult(result, "等待成长中心任务状态复核")
	job.Error = ""
	job.Ended = time.Now()
	job.Step = "待同步复核"
	s.jobMu.Unlock()

	n := &jobNotify{
		JobID: jobCopy.ID, Name: jobCopy.Name, Label: jobCopy.Label, Account: jobCopy.Account,
		Result: cloneJSONMap(result), ErrMsg: errMsg, Elapsed: time.Since(jobCopy.Started),
		StartSnapshots: clonePanelStartSnapshots(jobCopy.StartSnapshots),
		PointCaption:   panelStartPointCaption(jobCopy.StartSnapshots),
	}
	if len(n.StartSnapshots) > 0 {
		n.PointSnapshot = panelStartPointLines(s, n)
		s.enqueuePanelFollowup(n, pendingAccounts)
	} else {
		n.PointSnapshot = s.cachedBeanLines(n)
		n.PointCaption = "当前缓存总积分（任务未开始）"
	}
	go func() {
		s.notifyJobDone(n)
	}()
}

func makePendingVisibleResult(base map[string]any, msg string) map[string]any {
	result := cloneJSONMap(base)
	if result == nil {
		result = map[string]any{}
	}
	result["pending"] = true
	result["ok"] = false
	result["pending_msg"] = msg
	return result
}

func resolvePendingDailyResult(base map[string]any, pendingAccounts []string, statuses map[string]bool) map[string]any {
	result := cloneJSONMap(base)
	if result == nil {
		result = map[string]any{}
	}
	if accounts, ok := mapSlice(result["accounts"]); ok {
		for _, account := range accounts {
			id, _ := account["id"].(string)
			if containsString(pendingAccounts, id) {
				resolveDailyStepMaps(account, statuses[id], nil)
				if steps, ok := mapSlice(account["steps"]); ok {
					summary := summarizeSteps("日常", steps)
					account["ok"] = summary["ok"]
					account["pending"] = summary["pending"]
					account["msg"] = summary["msg"]
					account["steps"] = steps
				}
			}
		}
		result["accounts"] = accounts
		okCount, pendingCount, failCount := 0, 0, 0
		var lines []string
		for _, account := range accounts {
			id, _ := account["id"].(string)
			remark, _ := account["remark"].(string)
			msg, _ := account["msg"].(string)
			ok, _ := account["ok"].(bool)
			pending, _ := account["pending"].(bool)
			label := id
			if remark != "" {
				label = remark
			}
			mark := "✗"
			if ok {
				okCount++
				mark = "✓"
			} else if pending {
				pendingCount++
				mark = "⏳"
			} else {
				failCount++
			}
			lines = append(lines, mark+" "+label+"："+msg)
		}
		result["lines"] = lines
		result["ok"] = failCount == 0 && pendingCount == 0
		result["pending"] = pendingCount > 0
		result["msg"] = fmt.Sprintf("全部账号 · 一键日常：成功 %d，待同步 %d，失败 %d", okCount, pendingCount, failCount)
	} else if steps, ok := mapSlice(result["steps"]); ok {
		for i := range steps {
			steps[i] = resolveSingleDailyStep(steps[i], statuses[pendingAccountsFirst(pendingAccounts)], nil)
		}
		result["steps"] = steps
		label, _ := result["label"].(string)
		if label == "" {
			label = "日常"
		}
		for key, value := range summarizeSteps(label, steps) {
			result[key] = value
		}
	}
	result["pending"] = false
	return result
}

func resolveDailyStepMaps(result map[string]any, done bool, queryErr error) {
	if steps, ok := mapSlice(result["steps"]); ok {
		for i := range steps {
			steps[i] = resolveSingleDailyStep(steps[i], done, queryErr)
		}
		result["steps"] = steps
	}
}

func resolveSingleDailyStep(step map[string]any, done bool, queryErr error) map[string]any {
	pending, _ := step["pending"].(bool)
	if !pending {
		return step
	}
	step["pending"] = false
	if queryErr != nil {
		step["ok"] = false
		step["msg"] = "成长中心状态查询失败，无法确认"
		step["verification_error"] = true
	} else if done {
		step["ok"] = true
		step["msg"] = "Star 已完成，成长中心已同步"
	} else {
		step["ok"] = false
		step["msg"] = "最多 10 次复核后成长中心仍未显示完成"
	}
	if detail, ok := step["detail"].(map[string]any); ok {
		detail["pending_sync"] = false
		detail["completed"] = done && queryErr == nil
		step["detail"] = detail
	}
	return step
}

func pendingAccountsNotDone(accounts []string, statuses map[string]bool) []string {
	var unresolved []string
	for _, id := range accounts {
		if !statuses[id] {
			unresolved = append(unresolved, id)
		}
	}
	return unresolved
}

func appendResultMessage(value any, suffix string) string {
	msg, _ := value.(string)
	if msg == "" {
		return suffix
	}
	if strings.Contains(msg, suffix) {
		return msg
	}
	return msg + "；" + suffix
}

func appendUniqueStrings(dst []string, values ...string) []string {
	seen := make(map[string]bool, len(dst)+len(values))
	for _, value := range dst {
		if value != "" {
			seen[value] = true
		}
	}
	for _, value := range values {
		if value != "" && !seen[value] {
			dst = append(dst, value)
			seen[value] = true
		}
	}
	return dst
}

func containsString(values []string, needle string) bool {
	for _, value := range values {
		if value == needle {
			return true
		}
	}
	return false
}

func pendingAccountsFirst(accounts []string) string {
	if len(accounts) == 0 {
		return ""
	}
	return accounts[0]
}

func mapSlice(value any) ([]map[string]any, bool) {
	switch list := value.(type) {
	case []map[string]any:
		return list, true
	case []any:
		out := make([]map[string]any, 0, len(list))
		for _, item := range list {
			m, ok := item.(map[string]any)
			if !ok {
				return nil, false
			}
			out = append(out, m)
		}
		return out, true
	default:
		return nil, false
	}
}

func cloneJSONMap(value map[string]any) map[string]any {
	if value == nil {
		return nil
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	var copy map[string]any
	if json.Unmarshal(raw, &copy) != nil {
		return nil
	}
	return copy
}

func savePanelFollowupGroups(groups map[string]*panelFollowupGroup) error {
	if len(groups) == 0 {
		if err := os.Remove(panelFollowupPath()); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	raw, err := json.MarshalIndent(groups, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(panelFollowupPath(), raw, 0o600)
}

func loadLegacyDailyFollowup() (*panelFollowupGroup, bool) {
	raw, err := os.ReadFile(legacyDailyPendingPath())
	if err != nil {
		return nil, false
	}
	var legacy legacyDailyPendingGroup
	if json.Unmarshal(raw, &legacy) != nil || len(legacy.Jobs) == 0 {
		return nil, false
	}
	group := &panelFollowupGroup{
		Revision: legacy.Revision + 1,
		NextAt:   time.Now().Add(panelFollowupInterval),
		Accounts: map[string][]string{},
	}
	for _, old := range legacy.Jobs {
		tagsByAccount := legacyTagsForJob(old)
		for accountID, tags := range tagsByAccount {
			group.Accounts[accountID] = appendUniqueStrings(group.Accounts[accountID], tags...)
		}
		group.Jobs = append(group.Jobs, panelFollowupJob{
			ID: old.ID, Account: old.Account, Name: old.Name, Label: old.Label,
			Started: old.Started, Elapsed: old.Elapsed, BaseResult: old.BaseResult,
			ErrMsg: old.ErrMsg, TaskTags: tagsByAccount,
			PendingAccounts: append([]string(nil), old.PendingAccounts...),
		})
	}
	return group, true
}

func legacyTagsForJob(job legacyDailyJob) map[string][]string {
	tags := panelTaskTags(job.Name)
	result := map[string][]string{}
	if job.Account == batchAllID {
		var accounts []struct {
			ID string `json:"id"`
		}
		if raw, err := json.Marshal(job.BaseResult["accounts"]); err == nil && json.Unmarshal(raw, &accounts) == nil {
			for _, account := range accounts {
				result[account.ID] = append([]string(nil), tags...)
			}
		}
	} else if job.Account != "" {
		result[job.Account] = append([]string(nil), tags...)
	}
	return result
}
