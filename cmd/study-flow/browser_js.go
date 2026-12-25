package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall/js"
	"time"
	_ "time/tzdata"
)

// The first version of the Site stored a small JSON plan in localStorage.
// Use the same transaction for all its rows so a failed upgrade is retryable.
func (s *store) migrateBrowserPlan(raw string) error {
	if raw == "" {
		return nil
	}
	var old struct {
		Tasks   []task
		Windows []interval
	}
	if json.Unmarshal([]byte(raw), &old) != nil || old.Tasks == nil || old.Windows == nil {
		return errors.New("Не удалось прочитать старый план. Исходные данные сохранены.")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, t := range old.Tasks {
		if strings.TrimSpace(t.Title) == "" || t.Deadline.IsZero() || t.Remaining < 1 {
			return errors.New("Проверь задачи старого плана.")
		}
		if _, err := tx.Exec("INSERT INTO tasks(title, deadline, remaining, category) VALUES(?,?,?,?)", t.Title, t.Deadline.Unix(), t.Remaining, t.Category); err != nil {
			return err
		}
	}
	for _, w := range old.Windows {
		if !w.Start.Before(w.End) || w.Start.IsZero() {
			return errors.New("Проверь интервалы старого плана.")
		}
		if _, err := tx.Exec("INSERT INTO availability(start_at,end_at) VALUES(?,?)", w.Start.Unix(), w.End.Unix()); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Calls are serialized by the Worker. Only the two read-only Classroom scopes
// use the network. All plan handlers receive an in-memory HTTP request.
func browserRequest(handler http.Handler, client *classroomClient, args []js.Value) any {
	method, target, form := args[0].String(), args[1].String(), args[2].String()
	if client != nil {
		client.browserAccess = func() string { return args[3].String() }
	}
	req := httptest.NewRequest(method, "https://study.invalid"+target, strings.NewReader(form))
	if method == "POST" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	return map[string]any{"status": w.Code, "location": w.Header().Get("Location"), "html": w.Body.String()}
}

func main() {
	global := js.Global()
	loc, err := time.LoadLocation(global.Get("studyZone").String())
	if err != nil {
		global.Call("studyReady", "Не удалось определить часовой пояс браузера.")
		return
	}
	time.Local = loc
	s, err := openStore(context.Background(), "/browser.db")
	if err == nil {
		err = s.migrateBrowserPlan(global.Get("studyLegacy").String())
	}
	if err != nil {
		global.Call("studyReady", "Не удалось открыть план. "+err.Error())
		return
	}
	var client *classroomClient
	if global.Get("studyGoogle").Bool() {
		client = &classroomClient{Redirect: "https://study.invalid", http: &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
		s.classroom = client
	}
	handler := s.handler()
	run := js.FuncOf(func(_ js.Value, args []js.Value) any {
		resolve := args[4]
		go func() {
			defer func() {
				if recover() != nil {
					resolve.Invoke(map[string]any{"status": 500, "html": "Не удалось обработать запрос."})
				}
			}()
			resolve.Invoke(browserRequest(handler, client, args))
		}()
		return nil
	})
	global.Set("studyRequest", run)
	global.Call("studyReady", "")
	select {}
}
