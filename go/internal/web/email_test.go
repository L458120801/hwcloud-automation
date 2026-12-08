package web

import (
	"bytes"
	"io"
	"net/mail"
	"strings"
	"testing"

	"mime/quotedprintable"
)

func TestBuildEmailMessageQuotedPrintableBody(t *testing.T) {
	from := &mail.Address{Address: "sender@example.com"}
	recipients := []*mail.Address{{Address: "receiver@example.com"}}
	body := "任务已完成：星屑 ✅\n积分：1200  \r\n末尾行"

	message := buildEmailMessage(from, recipients, "任务通知", body)
	parsed, err := mail.ReadMessage(bytes.NewReader(message))
	if err != nil {
		t.Fatalf("parse generated message: %v", err)
	}
	if got := parsed.Header.Get("Content-Transfer-Encoding"); got != "quoted-printable" {
		t.Fatalf("Content-Transfer-Encoding = %q, want quoted-printable", got)
	}
	if got := parsed.Header.Get("Content-Type"); !strings.Contains(got, "charset=UTF-8") {
		t.Fatalf("Content-Type = %q, want UTF-8 charset", got)
	}

	for _, b := range message {
		if b >= 0x80 {
			t.Fatalf("message contains non-ASCII byte 0x%02x", b)
		}
	}

	decoded, err := io.ReadAll(quotedprintable.NewReader(parsed.Body))
	if err != nil {
		t.Fatalf("decode quoted-printable body: %v", err)
	}
	want := strings.ReplaceAll(body, "\r\n", "\n")
	want = strings.ReplaceAll(want, "\r", "\n")
	want = strings.ReplaceAll(want, "\n", "\r\n")
	if !bytes.Equal(decoded, []byte(want)) {
		t.Fatalf("decoded body mismatch:\n got: %q\nwant: %q", decoded, want)
	}
}

func TestTaskEmailStatusFailureWinsOverPending(t *testing.T) {
	result := map[string]any{
		"ok": false, "pending": true, "msg": "成功 2，待同步 1，失败 1",
		"steps": []map[string]any{
			{"name": "同步中", "ok": false, "pending": true},
			{"name": "执行失败", "ok": false, "msg": "网络错误"},
		},
	}
	status, event := taskEmailStatus(result, "")
	if status != "失败" || event != "task_fail" {
		t.Fatalf("mixed result classified as %q/%q, want 失败/task_fail", status, event)
	}
	if !emailEventEnabled(emailEvents{TaskFail: true}, event) {
		t.Fatal("mixed result should pass the task-fail notification setting")
	}
	if emailEventEnabled(emailEvents{TaskPending: true}, event) {
		t.Fatal("mixed result should not be gated by the task-pending setting")
	}
}

func TestTaskEmailStatusPurePendingRemainsPending(t *testing.T) {
	result := map[string]any{
		"ok": false, "pending": true,
		"steps": []map[string]any{{"name": "待人工", "ok": false, "pending": true, "manual": true}},
	}
	status, event := taskEmailStatus(result, "")
	if status != "待同步" || event != "task_pending" {
		t.Fatalf("pending-only result classified as %q/%q, want 待同步/task_pending", status, event)
	}
}

func TestTaskEmailStatusFindsFailureInTypedBatchAccounts(t *testing.T) {
	result := map[string]any{
		"ok": false, "pending": true,
		"accounts": []batchJobAccountResult{
			{OK: false, Pending: true, Steps: []map[string]any{{"ok": false, "pending": true}}},
			{OK: false, Msg: "账号离线，自动登录失败"},
		},
	}
	status, event := taskEmailStatus(result, "")
	if status != "失败" || event != "task_fail" {
		t.Fatalf("mixed batch result classified as %q/%q, want 失败/task_fail", status, event)
	}
	decoded := cloneJSONMap(result)
	status, event = taskEmailStatus(decoded, "")
	if status != "失败" || event != "task_fail" {
		t.Fatalf("JSON-decoded mixed batch classified as %q/%q, want 失败/task_fail", status, event)
	}
}
