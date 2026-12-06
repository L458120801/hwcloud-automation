package huawei

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestGrowTaskCatalogUsesCurrentNamesAndCycles(t *testing.T) {
	if TagAIDevDailyCaseView != "ai_native_daily_case" {
		t.Errorf("daily AI cloud task tag = %q, want ai_native_daily_case", TagAIDevDailyCaseView)
	}
	if TagAIDevWeeklyIssue != "ai_native_weekly_issue" {
		t.Errorf("weekly AI cloud task tag = %q, want ai_native_weekly_issue", TagAIDevWeeklyIssue)
	}
	want := map[string]GrowTaskDefinition{
		TagDailyLogin:         {Tag: TagDailyLogin, CycleType: "DAILY", Title: "每日签到"},
		TagDevSpace:           {Tag: TagDevSpace, CycleType: "DAILY", Title: "体验 AI DevSpace"},
		TagHMDailyCaseView:    {Tag: TagHMDailyCaseView, CycleType: "DAILY", Title: "每日浏览一个鸿蒙案例"},
		TagHMStarCaseRepo:     {Tag: TagHMStarCaseRepo, CycleType: "DAILY", Title: "Star一个鸿蒙案例代码仓"},
		TagAIDevDailyCaseView: {Tag: TagAIDevDailyCaseView, CycleType: "DAILY", Title: "体验AI云原生实践案例"},
		TagStarPracticeRepo:   {Tag: TagStarPracticeRepo, CycleType: "WEEKLY", Title: "每周Star一个Agent开发实践中心代码仓"},
		TagIssuePracticeRepo:  {Tag: TagIssuePracticeRepo, CycleType: "WEEKLY", Title: "每周给Agent开发实践中心代码仓提 Issue"},
		TagHMWeeklyCase:       {Tag: TagHMWeeklyCase, CycleType: "WEEKLY", Title: "每周实践一次鸿蒙案例"},
		TagAIDevWeeklyIssue:   {Tag: TagAIDevWeeklyIssue, CycleType: "WEEKLY", Title: "给AI云原生开发实践中心提 Issue"},
		TagPublishGallery:     {Tag: TagPublishGallery, CycleType: "MONTHLY", Title: "在开发者作品展览馆中发布作品"},
		TagGrapeOpenSource:    {Tag: TagGrapeOpenSource, CycleType: "LIMIT", Title: "Star开源项目Grape代码仓"},
	}
	if len(GrowTaskCatalog) != len(want) {
		t.Fatalf("catalog has %d tasks, want %d", len(GrowTaskCatalog), len(want))
	}
	seen := make(map[string]bool, len(want))
	for _, task := range GrowTaskCatalog {
		if seen[task.Tag] {
			t.Fatalf("duplicate task tag %q", task.Tag)
		}
		seen[task.Tag] = true
		if expected, ok := want[task.Tag]; !ok || task != expected {
			t.Errorf("unexpected task definition: %+v", task)
		}
	}
	if len(GrowTags["daily"]) != 5 || len(GrowTags["weekly"]) != 4 || len(GrowTags["monthly"]) != 1 {
		t.Fatalf("unexpected recurring task counts: daily=%d weekly=%d monthly=%d", len(GrowTags["daily"]), len(GrowTags["weekly"]), len(GrowTags["monthly"]))
	}
}

// fakeGrow 模拟新成长中心接口，验证客户端契约与错误处理。
func TestGrowClientContract(t *testing.T) {
	var signCalls int
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/hdgrowservice/user/info", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"code": 0, "message": "success", "data": map[string]any{
			"id": "u1", "domain_id": "d1", "total_points": 1000, "signed": false,
		}})
	})
	mux.HandleFunc("/api/v1/hdgrowservice/user/tasks", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("tasks must be POST, got %s", r.Method)
		}
		fin := true
		unfin := false
		json.NewEncoder(w).Encode(map[string]any{"code": 0, "message": "success", "data": map[string]any{
			"records": []map[string]any{
				{"id": "1", "task_tag": TagDailyLogin, "cycle_type": "DAILY", "is_finish": fin, "points": 10},
				{"id": "2", "task_tag": TagGrapeOpenSource, "cycle_type": "LIMIT", "is_finish": unfin, "points": 50},
			},
		}})
	})
	mux.HandleFunc("/api/v1/hdgrowservice/user/sign-in", func(w http.ResponseWriter, r *http.Request) {
		signCalls++
		json.NewEncoder(w).Encode(map[string]any{"code": 0, "message": "success", "data": map[string]any{
			"success": true, "points": 10, "total_points": 1010, "signed": true,
		}})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	apiBase := srv.URL + "/api/v1/hdgrowservice"

	// 用测试服务器替换 base：直接构造 client 指向 srv。
	dir := t.TempDir()
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "cookies.json"), []byte(`[{"name":"koocdp_sid","value":"x","domain":"grow.developer.huaweicloud.com","path":"/"}]`), 0o600)
	os.WriteFile(filepath.Join(dir, "meta.json"), []byte(`{"user_agent":"test-ua"}`), 0o600)

	s, err := NewGrowSessionForAccount(dir)
	if err != nil {
		t.Fatal(err)
	}
	u, err := s.UserInfoAt(apiBase)
	if err != nil {
		t.Fatal(err)
	}
	if u.TotalPoints != 1000 || u.Signed {
		t.Fatalf("unexpected user: %+v", u)
	}
	tasks, err := s.TasksAt(apiBase)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 2 || !tasks[0].Finished() || tasks[1].Finished() {
		t.Fatalf("unexpected tasks: %+v", tasks)
	}
	got := map[string]bool{}
	for _, task := range tasks {
		got[task.TaskTag] = task.Finished()
	}
	if !got[TagDailyLogin] || got[TagGrapeOpenSource] {
		t.Fatalf("tag status wrong: %+v", got)
	}
	r, err := s.SignInAt(apiBase)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Signed || r.TotalPoints != 1010 || signCalls != 1 {
		t.Fatalf("unexpected sign-in: %+v calls=%d", r, signCalls)
	}
}

func TestPersonalTasksMakesOnlyOneRequest(t *testing.T) {
	var userTasksCalls, publicTasksCalls int
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/hdgrowservice/user/tasks", func(w http.ResponseWriter, r *http.Request) {
		userTasksCalls++
		if r.Method != http.MethodPost {
			t.Fatalf("user tasks must be POST, got %s", r.Method)
		}
		json.NewEncoder(w).Encode(map[string]any{"code": 0, "message": "success", "data": map[string]any{
			"records": []map[string]any{{"task_tag": TagDailyLogin, "cycle_type": "DAILY", "is_finish": true}},
		}})
	})
	mux.HandleFunc("/api/v1/hdgrowservice/servlet/tasks", func(w http.ResponseWriter, r *http.Request) {
		publicTasksCalls++
		json.NewEncoder(w).Encode(map[string]any{"code": 0, "message": "success", "data": map[string]any{"records": []any{}}})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "cookies.json"), []byte(`[]`), 0o600); err != nil {
		t.Fatal(err)
	}
	session, err := NewGrowSessionForAccount(dir)
	if err != nil {
		t.Fatal(err)
	}
	tasks, err := session.PersonalTasksAt(srv.URL + "/api/v1/hdgrowservice")
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].TaskTag != TagDailyLogin {
		t.Fatalf("unexpected personal tasks: %+v", tasks)
	}
	if userTasksCalls != 1 || publicTasksCalls != 0 {
		t.Fatalf("request counts: user=%d public=%d, want user=1 public=0", userTasksCalls, publicTasksCalls)
	}
}

func TestFilterGrowTasksByPublicCatalogKeepsListFiltering(t *testing.T) {
	personal := []GrowTask{
		{TaskTag: TagDailyLogin},
		{TaskTag: TagICTInnovation},
		{TaskTag: TagAIDevDailyCaseView},
		{TaskTag: TagAIDevWeeklyIssue},
	}
	public := []GrowTask{{TaskTag: TagDailyLogin}}

	got := filterGrowTasksByPublicCatalog(personal, public)
	if len(got) != 2 {
		t.Fatalf("filtered task count = %d, want 2: %+v", len(got), got)
	}
	seen := map[string]bool{}
	for _, task := range got {
		seen[task.TaskTag] = true
	}
	if !seen[TagDailyLogin] || !seen[TagICTInnovation] {
		t.Errorf("public task or ICT whitelist task missing: %+v", got)
	}
	if seen[TagAIDevDailyCaseView] || seen[TagAIDevWeeklyIssue] {
		t.Errorf("private AI tasks should remain hidden from filtered task list: %+v", got)
	}
}

// TestGrowNotLoggedIn 验证 401 会被识别为登录过期而不是解析错误。
func TestGrowNotLoggedIn(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"code":10001,"message":"未登录或登录已过期","data":null}`))
	}))
	defer srv.Close()
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "cookies.json"), []byte(`[]`), 0o600)
	s, err := NewGrowSessionForAccount(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.UserInfoAt(srv.URL); err != ErrGrowNotLoggedIn {
		t.Fatalf("want ErrGrowNotLoggedIn, got %v", err)
	}
}

// TestGrowAPIError 验证业务 code != 0 时返回 GrowAPIError。
func TestGrowAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"code":20022,"message":"超出兑换上限","data":null}`))
	}))
	defer srv.Close()
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "cookies.json"), []byte(`[]`), 0o600)
	s, err := NewGrowSessionForAccount(dir)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.UserInfoAt(srv.URL)
	apiErr, ok := err.(*GrowAPIError)
	if !ok || apiErr.Code != 20022 {
		t.Fatalf("want GrowAPIError 20022, got %v", err)
	}
}
