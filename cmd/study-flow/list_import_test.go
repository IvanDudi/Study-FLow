package main

import (
	"context"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestListImportNoGoogle(t *testing.T) {
	s := openTestStore(t, filepath.Join(t.TempDir(), "list.db"), false)
	s.now = func() time.Time { return time.Date(2028, 2, 28, 23, 55, 0, 0, time.Local) }
	h := s.handler()
	for _, path := range []string{"/", "/classroom"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if path == "/classroom" {
			expectPreviewResponse(t, w, 200, "Google Classroom")
			if strings.Contains(w.Body.String(), "list-form") {
				t.Fatal("local tasks should be on the plan tab")
			}
			continue
		}
		expectPreviewResponse(t, w, 200, "list-form", `value="29/02/2028 18:00"`, `value="30"`)
		if strings.Contains(w.Body.String(), "ZgotmplZ") {
			t.Fatal("unsafe template placeholder")
		}
	}
	values := url.Values{"titles": {" А \r\n\nБ\nА\n"}, "category": {"Тест"}, "deadline": {"29/02/2028 18:00"}, "minutes": {"45"}}
	w := submitForm(h, "/import/list", 0, values)
	if w.Code != 303 || w.Header().Get("Location") != "/?imported=2#tasks" {
		t.Fatal(w.Code, w.Header())
	}
	expectPreviewResponse(t, submitForm(h, "/import/list", 0, values), 409, "План уже изменился")
	expectPreviewResponse(t, submitForm(h, "/import/list", 1, values), 400, "уже в плане")
	values.Set("titles", "Б\nВ")
	if submitForm(h, "/import/list", 1, values).Code != 303 {
		t.Fatal("mixed list")
	}
	data := testSnapshot(t, s)
	if data.revision != 2 || len(data.tasks) != 3 || data.tasks[0].Title != "А" || data.tasks[2].Category != "Тест" || data.tasks[2].Remaining != 45 {
		t.Fatalf("%+v", data)
	}
}

func TestListValidationAndRollback(t *testing.T) {
	s := openTestStore(t, filepath.Join(t.TempDir(), "list.db"), false)
	h := s.handler()
	for _, bad := range []string{" \n ", "Задача\n" + strings.Repeat("ж", 121)} {
		fields := url.Values{"titles": {bad}, "deadline": {"31/12/2030 23:59"}, "minutes": {"20"}}
		if w := submitForm(h, "/import/list", 0, fields); w.Code != 400 {
			t.Fatal(w.Code)
		}
	}
	_, err := s.db.Exec("CREATE TRIGGER reject_second BEFORE INSERT ON tasks WHEN NEW.title='B' BEGIN SELECT RAISE(FAIL,'failed'); END")
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.importList(context.Background(), 0, listDraft{Titles: "A\nB", Deadline: "31/12/2030 23:59", Minutes: "20"})
	if err == nil {
		t.Fatal("expected write error")
	}
	if data := testSnapshot(t, s); data.revision != 0 || len(data.tasks) > 0 {
		t.Fatal("partial write")
	}
}

func TestDashboardLoad(t *testing.T) {
	now := time.Date(2028, 2, 28, 21, 0, 0, 0, time.Local)
	b := block{Start: now.Add(2 * time.Hour), End: now.Add(4 * time.Hour)}
	load := (scheduleSelection{}).view(now, []block{b}).Days
	if len(load) != 2 || load[0].Blocks[0].Minutes() != 60 || load[1].Blocks[0].Minutes() != 60 {
		t.Fatal(load)
	}
	s := openTestStore(t, filepath.Join(t.TempDir(), "dashboard.db"), true)
	w := httptest.NewRecorder()
	s.handler().ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	expectPreviewResponse(t, w, 200, `class="schedule-day"`, `class="planned"`, `class="ring"`)
	if strings.Contains(w.Body.String(), "load-chart") {
		t.Fatal("unexpected weekly chart")
	}
	if strings.Contains(w.Body.String(), "ZgotmplZ") {
		t.Fatal("broken chart")
	}
}

func TestQuickSet(t *testing.T) {
	s := openTestStore(t, filepath.Join(t.TempDir(), "set.db"), false)
	fields := url.Values{"action": {"save-task"}, "title": {"A", "B"}, "minutes": {"30"}, "deadline": {"01/01/2030 18:00"}}
	if postForm(s.handler(), 0, fields) != 303 || len(testSnapshot(t, s).tasks) != 2 {
		t.Fatal("expected two tasks in one submission")
	}
}
