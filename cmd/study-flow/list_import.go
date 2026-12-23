package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type listDraft struct {
	Titles, Category, Deadline, Minutes string
}

func defaultTask(now time.Time) taskDraft {
	return taskDraft{Deadline: civilDay(now).AddDate(0, 0, 1).Format(dateOnly) + " 18:00", Minutes: "30"}
}

// A paste is a single revision. A stale tab or one invalid row must never
// leave a partially imported list.
func (s *store) importList(ctx context.Context, revision int64, draft listDraft) (int, error) {
	var items []task
	seen := make(map[string]bool)
	for i, line := range strings.Split(draft.Titles, "\n") {
		title := strings.TrimSpace(line)
		if title == "" || seen[title] {
			continue
		}
		seen[title] = true
		if len(items) >= 50 {
			return 0, formError("За один раз можно добавить до 50 задач.")
		}
		edit, err := parseChange(url.Values{"action": {"save-task"}, "title": {title}, "deadline": {draft.Deadline}, "minutes": {draft.Minutes}, "category": {draft.Category}})
		if err != nil {
			return 0, formError(fmt.Sprintf("Строка %d. %s", i+1, err))
		}
		if edit.task.Remaining == 0 {
			return 0, formError("Укажи хотя бы одну минуту на задачу.")
		}
		items = append(items, edit.task)
	}
	if len(items) == 0 {
		return 0, formError("Вставь хотя бы одно название задачи.")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if err := claimRevision(ctx, tx, revision); err != nil {
		return 0, err
	}
	count := 0
	for _, item := range items {
		result, err := tx.ExecContext(ctx, `INSERT INTO tasks(title,deadline,remaining,category)
   SELECT ?,?,?,? WHERE NOT EXISTS (
   SELECT 1 FROM tasks WHERE title=? AND deadline=? AND category=? AND remaining>0)`,
			item.Title, item.Deadline.Unix(), item.Remaining, item.Category, item.Title, item.Deadline.Unix(), item.Category)
		if err != nil {
			return 0, err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return 0, err
		}
		count += int(n)
	}
	if count == 0 {
		return 0, formError("Все эти задачи с таким сроком и категорией уже в плане.")
	}
	return count, tx.Commit()
}

func claimRevision(ctx context.Context, tx *sql.Tx, revision int64) error {
	result, err := tx.ExecContext(ctx, "UPDATE settings SET revision = revision + 1 WHERE id = 1 AND revision = ?", revision)
	return requireRow(result, err, errStale)
}

func (s *store) listHandler(writePage func(http.ResponseWriter, int, page)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" {
			http.Error(w, "Открой импорт в Study Flow.", http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 96<<10)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Не удалось прочитать список. Проверь размер файла.", http.StatusBadRequest)
			return
		}
		f := r.PostForm
		titles := f.Get("titles")
		if len(f["title"]) > 1 {
			titles = strings.Join(f["title"], "\n")
		}
		draft := listDraft{Titles: titles, Deadline: f.Get("deadline"), Minutes: f.Get("minutes"), Category: f.Get("category")}
		rev, err := strconv.ParseInt(f.Get("revision"), 10, 64)
		if err != nil || rev < 0 {
			http.Error(w, errStale.Error(), http.StatusConflict)
			return
		}
		count, err := s.importList(r.Context(), rev, draft)
		if err == nil {
			http.Redirect(w, r, "/?imported="+strconv.Itoa(count)+"#tasks", http.StatusSeeOther)
			return
		}
		var invalid formError
		status := http.StatusBadRequest
		message := "Не удалось записать список. Задачи не добавлены."
		switch {
		case errors.Is(err, errStale):
			status, message = http.StatusConflict, errStale.Error()
			if err := s.db.QueryRowContext(r.Context(), "SELECT revision FROM settings WHERE id=1").Scan(&rev); err != nil {
				http.Error(w, message, 500)
				return
			}
		case errors.As(err, &invalid):
			message = invalid.Error()
		default:
			status = http.StatusInternalServerError
		}
		writePage(w, status, page{FormURL: "/", CalendarURL: "/?mode=calendar", Now: s.localMinute(), Batch: &draft, Revision: rev, Message: message})
	}
}
