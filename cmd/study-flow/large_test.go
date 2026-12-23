package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func largeStore(t testing.TB) *store {
	t.Helper()
	s, err := openStore(context.Background(), filepath.Join(t.TempDir(), "bench.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.db.Close() })
	s.now = func() time.Time { return time.Unix(1800000000, 0) }
	_, err = s.db.Exec(`
 WITH RECURSIVE n(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM n WHERE i<1000)
 INSERT INTO tasks(title,deadline,remaining) SELECT 'Task '||i,1800000000+i*3600,30 FROM n;
 INSERT INTO availability(start_at,end_at) SELECT deadline-3600,deadline FROM tasks;
 WITH RECURSIVE n(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM n WHERE i<10000)
 INSERT INTO history(task_id,title,start_at,end_at) SELECT 1,'Done',1800000000-i*3600,1800001800-i*3600 FROM n;`)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func BenchmarkLargeSnapshot(b *testing.B) {
	s := largeStore(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := s.snapshot(context.Background()); err != nil {
			b.Fatal(err)
		}
	}
}

func TestPlanningHistoryRange(t *testing.T) {
	s := largeStore(t)
	now := s.localMinute().Unix()
	_, err := s.db.Exec("INSERT INTO history(task_id,title,start_at,end_at) VALUES (1,'future',?,?),(1,'ongoing',?,?),(1,'ended',?,?)", now+600, now+1200, now-300, now+300, now-600, now)
	if err != nil {
		t.Fatal(err)
	}
	data, err := s.snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(data.history) != 2 || data.history[0].Title != "ongoing" || data.history[1].Title != "future" || len(data.recentBlocks) != 5 {
		t.Fatalf("planning read %d blocks, recent %d", len(data.history), len(data.recentBlocks))
	}
	if first := data.plan().Blocks[0]; first.Start.Unix() != now+300 || first.End.Unix() != now+600 {
		t.Fatalf("bad gap %v", first)
	}
}

func TestHistoryQueryPlan(t *testing.T) {
	s := largeStore(t)
	rows, err := s.db.Query("EXPLAIN QUERY PLAN "+planningHistorySQL, s.localMinute().Unix())
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	usedIndex := false
	for rows.Next() {
		var id, parent, unused int
		var detail string
		if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
			t.Fatal(err)
		}
		t.Log(detail)
		usedIndex = usedIndex || strings.Contains(detail, "history_by_end")
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if !usedIndex {
		t.Error("query did not use history_by_end")
	}
}
