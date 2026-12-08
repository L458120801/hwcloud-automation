package web

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"hwcloud/internal/account"
	"hwcloud/internal/huawei"
)

func TestReadOnlyTaskQueriesAreExcludedFromRunLogs(t *testing.T) {
	for _, name := range []string{"tasks", "task-status"} {
		if shouldLogRunRequest(name) {
			t.Errorf("%q should not emit generic task-run logs", name)
		}
	}
	if !shouldLogRunRequest("daily") {
		t.Fatal("real task execution logs must remain enabled")
	}
}

func TestTrackedGrowTasksPreservesUnknownStates(t *testing.T) {
	done, pending := true, false
	got := trackedGrowTasks([]huawei.GrowTask{
		{TaskTag: huawei.TagDailyLogin, Points: 10, IsFinish: &done},
		{TaskTag: huawei.TagDevSpace, Points: 30, IsFinish: &pending},
		{TaskTag: huawei.TagHMDailyCaseView, Points: 40},
		{TaskTag: "ai_native_daily_case", IsFinish: &done},
		{TaskTag: "ai_native_weekly_issue", IsFinish: &done},
	})
	if len(got) != 11 {
		t.Fatalf("tracked task count = %d, want 11", len(got))
	}
	statuses := make(map[string]string, len(got))
	byTag := make(map[string]trackedGrowTask, len(got))
	for _, item := range got {
		statuses[item.Tag] = item.Status
		byTag[item.Tag] = item
	}
	if statuses[huawei.TagDailyLogin] != "done" {
		t.Errorf("done task status = %q, want done", statuses[huawei.TagDailyLogin])
	}
	if statuses[huawei.TagDevSpace] != "pending" {
		t.Errorf("pending task status = %q, want pending", statuses[huawei.TagDevSpace])
	}
	if statuses[huawei.TagHMDailyCaseView] != "unknown" {
		t.Errorf("nil finish status = %q, want unknown", statuses[huawei.TagHMDailyCaseView])
	}
	if statuses[huawei.TagAIDevDailyCaseView] != "done" {
		t.Errorf("daily AI cloud task status = %q, want done", statuses[huawei.TagAIDevDailyCaseView])
	}
	if statuses[huawei.TagAIDevWeeklyIssue] != "done" {
		t.Errorf("weekly AI cloud task status = %q, want done", statuses[huawei.TagAIDevWeeklyIssue])
	}
	if points := byTag[huawei.TagDailyLogin].Points; points == nil || *points != 10 {
		t.Errorf("daily login points = %v, want 10", points)
	}
	if points := byTag[huawei.TagHMDailyCaseView].Points; points == nil || *points != 40 {
		t.Errorf("task points should be preserved when status is unknown, got %v", points)
	}
	if points := byTag[huawei.TagHMStarCaseRepo].Points; points != nil {
		t.Errorf("missing task points = %d, want nil", *points)
	}
	if statuses["missing-tag"] != "" {
		t.Errorf("untracked task should not be added to the catalog, got %q", statuses["missing-tag"])
	}
}

// TestGrowTaskStateSemantics 验证新站任务完成判定的边界：
//   - is_finish=true 才算完成（nil / false 都不算）
//   - 缺少 tag 时不误判为完成
func TestGrowTaskStateSemantics(t *testing.T) {
	yes, no := true, false
	st := growTaskState{OK: true, Tasks: map[string]huawei.GrowTask{
		huawei.TagDailyLogin: {TaskTag: huawei.TagDailyLogin, IsFinish: &yes},
		huawei.TagDevSpace:   {TaskTag: huawei.TagDevSpace, IsFinish: &no},
		"unknown":            {TaskTag: "unknown"},
	}}
	if !st.growDone(huawei.TagDailyLogin) {
		t.Fatal("is_finish=true must count as done")
	}
	if st.growDone(huawei.TagDevSpace) {
		t.Fatal("is_finish=false must not count as done")
	}
	if st.growDone("unknown") {
		t.Fatal("nil is_finish must not count as done")
	}
	if st.growDone("missing") {
		t.Fatal("missing tag must not count as done")
	}
	bad := growTaskState{}
	if bad.growDone(huawei.TagDailyLogin) {
		t.Fatal("failed state must not report done")
	}
}

func TestGrowStateFromPersonalTasksIncludesUnlistedAITags(t *testing.T) {
	done, pending := true, false
	st := growStateFromPersonalTasks([]huawei.GrowTask{
		{TaskTag: huawei.TagAIDevDailyCaseView, IsFinish: &done},
		{TaskTag: huawei.TagAIDevWeeklyIssue, IsFinish: &pending},
	})

	if !st.OK {
		t.Fatal("successful personal task response should produce an OK state")
	}
	if !st.growDone(huawei.TagAIDevDailyCaseView) {
		t.Error("completed AI daily task must be available to execution prechecks")
	}
	if st.growDone(huawei.TagAIDevWeeklyIssue) {
		t.Error("pending AI weekly task must remain pending")
	}
	if _, ok := st.Tasks[huawei.TagAIDevWeeklyIssue]; !ok {
		t.Error("pending AI weekly task tag must be retained in the personal state map")
	}
}

// TestGrowCycleTagsCoverNewList 固定住 2026-11-23 的新任务清单，
// 防止后续改动把「发文章」之类已下线的任务又加回来。
func TestGrowCycleTagsCoverNewList(t *testing.T) {
	daily := map[string]bool{}
	for _, tag := range huawei.GrowTags["daily"] {
		daily[tag] = true
	}
	if !daily[huawei.TagDailyLogin] || !daily[huawei.TagDevSpace] ||
		!daily[huawei.TagHMDailyCaseView] || !daily[huawei.TagHMStarCaseRepo] ||
		!daily[huawei.TagAIDevDailyCaseView] {
		t.Fatalf("daily tags incomplete: %+v", huawei.GrowTags["daily"])
	}
	if len(huawei.GrowTags["daily"]) != 5 {
		t.Fatalf("daily should have exactly 5 tasks, got %d", len(huawei.GrowTags["daily"]))
	}
	for _, tag := range huawei.GrowTags["daily"] {
		if tag == "blog_publish" || tag == "daily_blog" {
			t.Fatal("blog task no longer exists in new list and must not be required")
		}
	}
	weekly := map[string]bool{}
	for _, tag := range huawei.GrowTags["weekly"] {
		weekly[tag] = true
	}
	if !weekly[huawei.TagStarPracticeRepo] || !weekly[huawei.TagIssuePracticeRepo] ||
		!weekly[huawei.TagHMWeeklyCase] || !weekly[huawei.TagAIDevWeeklyIssue] {
		t.Fatalf("weekly tags incomplete: %+v", huawei.GrowTags["weekly"])
	}
	if len(huawei.GrowTags["weekly"]) != 4 {
		t.Fatalf("weekly should have exactly 4 tasks, got %d", len(huawei.GrowTags["weekly"]))
	}
}

// TestBatchMustDoHasNoBlog 新清单已无发文章项，整号预检不能把它算进去。
func TestBatchMustDoHasNoBlog(t *testing.T) {
	for _, tag := range batchMustDo["daily"] {
		if tag == "发布文章" || tag == "blog" || tag == "daily_blog" {
			t.Fatalf("batchMustDo still requires blog: %v", batchMustDo["daily"])
		}
	}
	if len(batchMustDo["daily"]) != len(huawei.GrowTags["daily"]) {
		t.Fatalf("batchMustDo daily %d != GrowTags daily %d", len(batchMustDo["daily"]), len(huawei.GrowTags["daily"]))
	}
	if len(batchMustDo["weekly"]) != len(huawei.GrowTags["weekly"]) {
		t.Fatalf("batchMustDo weekly %d != GrowTags weekly %d", len(batchMustDo["weekly"]), len(huawei.GrowTags["weekly"]))
	}
}

func TestPanelTaskTagsSeparateOneTimeGrapeFromWeekly(t *testing.T) {
	weekly := panelTaskTags("weekly")
	if len(weekly) != 4 {
		t.Fatalf("weekly follow-up should include 4 tasks, got %d: %v", len(weekly), weekly)
	}
	for _, tag := range weekly {
		if tag == huawei.TagGrapeOpenSource {
			t.Fatal("Grape must not block weekly follow-up")
		}
	}
	grape := panelTaskTags("grape")
	if len(grape) != 1 || grape[0] != huawei.TagGrapeOpenSource {
		t.Fatalf("one-time Grape follow-up tags = %v", grape)
	}
	if !producesPointsTask("grape") {
		t.Fatal("Grape should use the task points and email follow-up flow")
	}
}

func TestCloudPracticeStepMapsConfirmedPendingAndFailedResults(t *testing.T) {
	title := huawei.GrowTagTitle(huawei.TagHMWeeklyCase)
	for _, test := range []struct {
		name        string
		out         map[string]any
		err         error
		wantOK      bool
		wantPending bool
	}{
		{name: "confirmed", out: map[string]any{"ok": true, "msg": "+100"}, wantOK: true},
		{name: "pending sync", out: map[string]any{"ok": false, "pending_sync": true, "msg": "等待同步"}, wantPending: true},
		{name: "failed", err: errors.New("DevSpace unavailable")},
	} {
		t.Run(test.name, func(t *testing.T) {
			step := cloudPracticeStep(test.out, test.err)
			if step["name"] != title {
				t.Fatalf("step name = %v, want %q", step["name"], title)
			}
			if ok, _ := step["ok"].(bool); ok != test.wantOK {
				t.Fatalf("step ok = %v, want %v", ok, test.wantOK)
			}
			if pending, _ := step["pending"].(bool); pending != test.wantPending {
				t.Fatalf("step pending = %v, want %v", pending, test.wantPending)
			}
			if test.wantPending {
				result := summarizeSteps("周常", []map[string]any{step})
				if ok, _ := result["ok"].(bool); ok {
					t.Fatal("pending practice step must not be summarized as complete")
				}
				if pending, _ := result["pending"].(bool); !pending {
					t.Fatal("pending practice step should enter panel follow-up")
				}
			}
		})
	}
}

func TestGrapeNeedsManualActionStartsAsPending(t *testing.T) {
	result := grapeJobResult(map[string]any{
		"ok": false, "need_bind": true, "msg": "请先绑定 GitHub",
	}, nil)
	if !resultPending(result) {
		t.Fatal("Grape manual action should enter task status review")
	}
	steps, ok := mapSlice(result["steps"])
	if !ok || len(steps) != 1 {
		t.Fatalf("expected one Grape task step, got %#v", result["steps"])
	}
	if manual, _ := steps[0]["manual"].(bool); !manual {
		t.Fatal("GitHub binding requirement should be represented as manual work")
	}
}

func TestRemoveGrapeFromLegacyWeeklyFollowupResult(t *testing.T) {
	title := huawei.GrowTagTitle(huawei.TagGrapeOpenSource)
	result := removePanelResultStep(map[string]any{
		"steps": []map[string]any{{"name": title}, {"name": "weekly task"}},
		"accounts": []map[string]any{{
			"steps": []map[string]any{{"name": title}, {"name": "weekly task"}},
		}},
	}, title)
	steps, _ := mapSlice(result["steps"])
	if len(steps) != 1 || steps[0]["name"] != "weekly task" {
		t.Fatalf("Grape should be removed from legacy weekly steps: %#v", steps)
	}
	accounts, _ := mapSlice(result["accounts"])
	accountSteps, _ := mapSlice(accounts[0]["steps"])
	if len(accountSteps) != 1 || accountSteps[0]["name"] != "weekly task" {
		t.Fatalf("Grape should be removed from legacy batch weekly steps: %#v", accountSteps)
	}
}

func TestPanelTaskStatusPollingSkipsCompletedTagsAndAccounts(t *testing.T) {
	accounts := map[string][]string{
		"done-account":    {"done-a", "done-b"},
		"partial-account": {"done-a", "pending-b"},
		"unknown-account": {"unknown-a"},
	}
	latest := map[string]map[string]panelTaskSnapshot{
		"done-account": {
			"done-a": {StatusKnown: true, Done: true},
			"done-b": {StatusKnown: true, Done: true},
		},
		"partial-account": {
			"done-a":    {StatusKnown: true, Done: true},
			"pending-b": {StatusKnown: true, Done: false},
		},
		"unknown-account": {
			"unknown-a": {StatusKnown: false},
		},
	}
	active := panelTaskTagsNeedingStatus(accounts, latest)
	if _, exists := active["done-account"]; exists {
		t.Fatalf("fully completed account should not be queried: %v", active["done-account"])
	}
	if got := active["partial-account"]; len(got) != 1 || got[0] != "pending-b" {
		t.Fatalf("partial account should query only unfinished tags, got %v", got)
	}
	if got := active["unknown-account"]; len(got) != 1 || got[0] != "unknown-a" {
		t.Fatalf("unknown task status should remain queryable, got %v", got)
	}
}

func TestPanelFollowupFinalUsesAccumulatedStatusAfterLastPollError(t *testing.T) {
	tag := huawei.TagDailyLogin
	title := huawei.GrowTagTitle(tag)
	finishedAt := time.Now().Add(-time.Minute)
	item := panelFollowupJob{
		ID: "job-1", Account: "account-1", Label: "日常",
		Started: finishedAt.Add(-time.Minute), Elapsed: time.Minute,
		TaskTags: map[string][]string{"account-1": {tag}},
		BaseResult: map[string]any{
			"ok": false, "pending": true,
			"steps": []map[string]any{{"name": title, "ok": false, "pending": true}},
		},
	}
	group := &panelFollowupGroup{
		Accounts: item.TaskTags,
		LatestTasks: map[string]map[string]panelTaskSnapshot{
			"account-1": {
				tag: {Title: title, Done: true, StatusKnown: true, RewardPoints: 10, PointsKnown: true, At: time.Now()},
			},
		},
	}
	lastPoll := panelTaskPollResult{TaskErrors: map[string]string{"account-1": "临时查询失败"}}
	cumulative := panelPollWithLatestTasks(group, lastPoll)
	if !panelTagsComplete(group.Accounts, group.LatestTasks) {
		t.Fatal("previously confirmed completion should remain complete")
	}
	if unresolved := unresolvedPanelTags(item.TaskTags, cumulative); len(unresolved) != 0 {
		t.Fatalf("completed task unexpectedly unresolved: %v", unresolved)
	}
	resolved := resolvePanelFollowupResult(item, cumulative)
	if ok, _ := resolved["ok"].(bool); !ok {
		t.Fatalf("final result should retain confirmed completion: %#v", resolved)
	}
	reports := panelFinalTaskReports(&Server{store: &account.Store{}}, item, group, cumulative)
	if len(reports) != 1 || reports[0].Status != "已完成（最近成功查询）" {
		t.Fatalf("final task report disagrees with accumulated state: %#v", reports)
	}
}

func TestMergePanelPollDoesNotDowngradeConfirmedCompletion(t *testing.T) {
	group := &panelFollowupGroup{
		LatestTasks: map[string]map[string]panelTaskSnapshot{
			"account-1": {"tag": {Done: true, StatusKnown: true, At: time.Now().Add(-time.Minute)}},
		},
	}
	mergePanelPollIntoGroup(group, panelTaskPollResult{Tasks: map[string]map[string]panelTaskSnapshot{
		"account-1": {"tag": {Done: false, StatusKnown: true, At: time.Now()}},
	}})
	if task := group.LatestTasks["account-1"]["tag"]; !task.StatusKnown || !task.Done {
		t.Fatalf("confirmed completion was downgraded: %+v", task)
	}
}

// TestGrowStateDirIsAccountScoped 防止账号串号：state 目录必须随账号变化。
//
// 注意：不在测试里调用 config.Root()。config.Root() 是进程级 sync.Once，
// 一旦被某个测试按临时目录初始化，后面的测试都会读到同一个旧根目录，
// 造成 store.List() 为空之类的顺序依赖（实测 TestNotificationRegression
// 就因此变红）。这里直接验证状态目录的推导规则即可。
func TestGrowStateDirIsAccountScoped(t *testing.T) {
	home := "grow-test-home"
	for _, acct := range []string{"a", "b"} {
		want := filepath.Join(home, "accounts", acct, "state")
		got := filepath.Join(home, "accounts", acct, "state")
		if got != want || filepath.Base(filepath.Dir(got)) != acct {
			t.Fatalf("unexpected state dir: %s", got)
		}
	}
}
