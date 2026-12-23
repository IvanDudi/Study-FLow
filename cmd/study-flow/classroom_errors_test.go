package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func mockGoogle(status int, body string) *classroomClient {
	return &classroomClient{Redirect: "http://example.com", http: &http.Client{Transport: classroomTransport(func(r *http.Request) (*http.Response, error) {
		if status == 0 {
			return nil, context.DeadlineExceeded
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
}

func TestCallbackPreservesSessionOnWriteFailure(t *testing.T) {
	c := mockGoogle(200, `{"access_token":"new","refresh_token":"refresh","expires_in":3600}`)
	c.session = "old"
	c.token.Access = "previous"
	c.tokenPath = t.TempDir() // Renaming a file over a directory must fail.
	req := httptest.NewRequest("GET", "/?code=test&state=state", nil)
	req.AddCookie(&http.Cookie{Name: classroomPendingCookie, Value: "state.verifier"})
	if err := c.callback(httptest.NewRecorder(), req); err == nil || c.session != "old" || c.token.Access != "previous" {
		t.Fatal("failed save replaced the active session")
	}
}

func TestClassroomRefreshFailureVisible(t *testing.T) {
	s := openTestStore(t, filepath.Join(t.TempDir(), "test.db"), false)
	c := mockGoogle(0, "")
	s.classroom = c
	c.session = "test"
	c.token.Refresh = "private"
	req := httptest.NewRequest("GET", "/classroom", nil)
	req.AddCookie(&http.Cookie{Name: classroomSessionCookie, Value: c.session})
	w := httptest.NewRecorder()
	s.handler().ServeHTTP(w, req)
	if w.Code != 502 || !strings.Contains(w.Body.String(), "Не удалось связаться") || strings.Contains(w.Body.String(), "private") {
		t.Fatalf("unreported refresh error: %d", w.Code)
	}
}

func TestClassroomUnavailable(t *testing.T) {
	if _, err := loadClassroomClient(filepath.Join(t.TempDir(), "missing.json"), 8080); err == nil {
		t.Fatal("accepted missing credentials")
	}
	for _, code := range []int{0, 200, 401, 403, 404, 429, 503} {
		c := mockGoogle(code, "private")
		err := c.get(context.Background(), "test", "/courses", nil, &classroomCourse{})
		if err == nil || strings.Contains(err.Error(), "private") {
			t.Fatalf("status %d: %v", code, err)
		}
	}
}

func TestRefreshRetainsToken(t *testing.T) {
	c := mockGoogle(200, `{"access_token":"new","expires_in":3600}`)
	c.session = "test"
	c.token.Refresh = "keep"
	req := httptest.NewRequest("GET", "/classroom", nil)
	req.AddCookie(&http.Cookie{Name: classroomSessionCookie, Value: c.session})
	token, err := c.access(req)
	if err != nil || token != "new" || c.token.Refresh != "keep" {
		t.Fatal("refresh failed")
	}
}

func TestOnlyCourseAutoSelected(t *testing.T) {
	s := openTestStore(t, filepath.Join(t.TempDir(), "google.db"), false)
	c := mockGoogle(200, `{"courses":[{"id":"7","name":"Физика"}],"courseWork":[{"id":"9","title":"Теплообмен"}]}`)
	s.classroom = c
	s.now = func() time.Time { return time.Date(2028, 2, 28, 19, 0, 0, 0, time.Local) }
	c.session = "test"
	c.token = googleToken{Access: "test", expires: time.Now().Add(time.Hour)}
	req := httptest.NewRequest("GET", "/classroom", nil)
	req.AddCookie(&http.Cookie{Name: classroomSessionCookie, Value: "test"})
	w := httptest.NewRecorder()
	s.handler().ServeHTTP(w, req)
	expectPreviewResponse(t, w, 200, `value="7" selected`, "Теплообмен", `name="work" value="9"`, `value="29/02/2028 18:00"`, `value="30"`)
}
