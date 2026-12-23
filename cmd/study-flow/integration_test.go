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

func TestEmbeddedAssetsAndHealth(t *testing.T) {
	s := openTestStore(t, filepath.Join(t.TempDir(), "web.db"), false)
	h := s.handler()
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	for path, kind := range map[string]string{"css/dashboard.css": "text/css", "js/import.js": "javascript", "css/style.css": "text/css", "js/forms.js": "javascript", "js/calendar.js": "javascript", "js/app.js": "javascript", "js/classroom.js": "javascript"} {
		w := get("/web/" + path)
		if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), kind) || w.Body.Len() == 0 {
			t.Errorf("%s: %d %v", path, w.Code, w.Header())
		}
	}
	if get("/web/templates/plan.html").Code != 404 || get("/healthz").Code != 204 {
		t.Fatal("unexpected route status")
	}
	if err := s.db.Close(); err != nil {
		t.Fatal(err)
	}
	if get("/healthz").Code != 503 {
		t.Fatal("unavailable database reported healthy")
	}
}

func TestLeapDayRepeatAndOverlap(t *testing.T) {
	now := time.Date(2028, 2, 29, 23, 0, 0, 0, time.UTC)
	s := state{now: now, weeklyRules: []weeklyRule{{ID: 1, From: "2028-02-29", Until: "2028-02-29", Days: 2, StartMinute: 1380, EndMinute: 60}},
		tasks: []task{{ID: 1, Remaining: 120, Deadline: now.Add(2 * time.Hour)}, {ID: 2, Remaining: 10, Deadline: now}, {ID: 3, Deadline: now}},
		pins:  []block{{PinID: 1, TaskID: 1, Start: now, End: now.Add(time.Hour)}, {PinID: 2, TaskID: 1, Start: now.Add(30 * time.Minute), End: now.Add(time.Hour)}}}
	p := s.plan()
	if len(p.Pins) != 2 || p.Pins[0].Issue != "" || !strings.Contains(p.Pins[1].Issue, "пересекается") || !p.Outcomes[0].Overdue || p.Outcomes[1].Overdue || p.Outcomes[2].Planned != 120 {
		t.Fatalf("%+v", p)
	}
}

func TestEarlyCompletionReplayAndReport(t *testing.T) {
	s := openTestStore(t, filepath.Join(t.TempDir(), "early.db"), false)
	now := time.Date(2028, 2, 21, 10, 0, 0, 0, time.Local)
	s.now = func() time.Time { return now }
	h := s.handler()
	for _, date := range []string{"29/02/2027 10:00", "29/02/2028 24:00", "01/01/0000 00:00"} {
		if postForm(h, 0, url.Values{"action": {"save-task"}, "title": {"Test"}, "deadline": {date}, "minutes": {"30"}}) != 400 {
			t.Fatalf("accepted %s", date)
		}
	}
	if postForm(h, 0, url.Values{"action": {"save-task"}, "title": {"Test"}, "deadline": {"29/02/2028 12:00"}, "minutes": {"30"}}) != 303 || postForm(h, 1, url.Values{"action": {"save-window"}, "start": {"29/02/2028 11:00"}, "end": {"29/02/2028 12:00"}}) != 303 {
		t.Fatal("setup failed")
	}
	edit := change{action: "complete", now: now}
	ctx := context.Background()
	if err := s.apply(ctx, 2, edit); err != nil {
		t.Fatal(err)
	}
	if err := s.apply(ctx, 2, edit); err != errStale {
		t.Fatalf("replay: %v", err)
	}
	if err := s.apply(ctx, 3, change{action: "remove-task", task: task{ID: 1}}); err != nil {
		t.Fatal(err)
	}
	day := civilDay(now).AddDate(0, 0, 8)
	for date, want := range map[*time.Time]int{nil: 0, &day: 30} {
		r, err := s.weeklyReport(ctx, date)
		if err != nil || r.Minutes != want {
			t.Fatalf("got %d want %d: %v", r.Minutes, want, err)
		}
	}
}

func TestVersionFiveHistoryIndexUpgrade(t *testing.T) {
	path := filepath.Join(t.TempDir(), "upgrade.db")
	s := openTestStore(t, path, false)
	if _, err := s.db.Exec("DROP INDEX history_by_end; INSERT INTO history(task_id,title,start_at,end_at) VALUES (7,'old',0,60)"); err != nil {
		t.Fatal(err)
	}
	if err := s.db.Close(); err != nil {
		t.Fatal(err)
	}
	s = openTestStore(t, path, false)
	var count int
	if err := s.db.QueryRow("SELECT count(*) FROM history INDEXED BY history_by_end WHERE end_at>0").Scan(&count); err != nil || count != 1 {
		t.Fatalf("upgrade: %d %v", count, err)
	}
}

func TestOngoingPinChecksPastOverlap(t *testing.T) {
	s := openTestStore(t, filepath.Join(t.TempDir(), "pin.db"), false)
	s.now = func() time.Time { return time.Unix(3600, 0) }
	_, err := s.db.Exec(`
 INSERT INTO tasks(title,deadline,remaining) VALUES ('Test',7200,60);
 INSERT INTO availability(start_at,end_at) VALUES (0,7200);
 INSERT INTO pinned_blocks(task_id,start_at,end_at) VALUES (1,1800,5400);
 INSERT INTO history(task_id,title,start_at,end_at) VALUES (2,'Done',1800,2400);`)
	if err != nil {
		t.Fatal(err)
	}
	data, err := s.snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if pins := data.plan().Pins; len(pins) != 1 || pins[0].Issue == "" {
		t.Fatalf("missed conflict: %v", pins)
	}
}
