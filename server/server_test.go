package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/kokeshiM0chi/lean-go-api-check/internal/store"
)

func newTestServer() http.Handler {
	gin.SetMode(gin.TestMode)
	return New(store.New(DemoDocs()), DemoAccounts())
}

func do(t *testing.T, h http.Handler, method, path, token string, body any) (int, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func login(t *testing.T, h http.Handler, name, password string) string {
	t.Helper()
	code, out := do(t, h, "POST", "/login", "", map[string]string{"name": name, "password": password})
	if code != http.StatusOK {
		t.Fatalf("login %s: status %d", name, code)
	}
	return out["token"].(string)
}

func TestLoginRequired(t *testing.T) {
	h := newTestServer()
	if code, _ := do(t, h, "GET", "/me/docs", "", nil); code != http.StatusUnauthorized {
		t.Errorf("no token: status %d, want 401", code)
	}
	if code, _ := do(t, h, "POST", "/login", "", map[string]string{"name": "alice", "password": "wrong"}); code != http.StatusUnauthorized {
		t.Errorf("wrong password: status %d, want 401", code)
	}
}

func TestAliceCannotTouchBobsDoc(t *testing.T) {
	h := newTestServer()
	alice := login(t, h, "alice", "alice-pass")
	bob := login(t, h, "bob", "bob-pass")

	if code, _ := do(t, h, "GET", "/docs/1", alice, nil); code != http.StatusOK {
		t.Errorf("alice GET own doc: status %d, want 200", code)
	}
	if code, _ := do(t, h, "GET", "/docs/3", alice, nil); code != http.StatusForbidden {
		t.Errorf("alice GET bob's doc: status %d, want 403", code)
	}
	if code, _ := do(t, h, "PUT", "/docs/3", alice, map[string]string{"body": "書き換えた"}); code != http.StatusForbidden {
		t.Errorf("alice PUT bob's doc: status %d, want 403", code)
	}
	_, doc := do(t, h, "GET", "/docs/3", bob, nil)
	if doc["body"] != "誰にも見せない" {
		t.Errorf("bob's doc changed: %v", doc["body"])
	}

	_, list := do(t, h, "GET", "/me/docs", alice, nil)
	for _, d := range list["docs"].([]any) {
		if owner := d.(map[string]any)["owner"]; owner != float64(1) {
			t.Errorf("alice's list contains a doc owned by %v", owner)
		}
	}
	if n := len(list["docs"].([]any)); n != 2 {
		t.Errorf("alice's list has %d docs, want 2", n)
	}
}

func TestUpdateOwnDoc(t *testing.T) {
	h := newTestServer()
	alice := login(t, h, "alice", "alice-pass")
	if code, _ := do(t, h, "PUT", "/docs/2", alice, map[string]any{"owner": 1, "body": "更新した"}); code != http.StatusOK {
		t.Fatalf("alice PUT own doc: status %d, want 200", code)
	}
	_, doc := do(t, h, "GET", "/docs/2", alice, nil)
	if doc["body"] != "更新した" {
		t.Errorf("body = %v, want 更新した", doc["body"])
	}
}
