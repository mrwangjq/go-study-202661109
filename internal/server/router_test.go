package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	_ "github.com/mrwangjq/go-study-202661109/docs"
	"github.com/mrwangjq/go-study-202661109/internal/model"
	"github.com/mrwangjq/go-study-202661109/internal/response"
	"github.com/mrwangjq/go-study-202661109/internal/store"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func newTestRouter() *gin.Engine {
	return NewRouter(store.NewUserStore())
}

func doRequest(t *testing.T, router http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}

	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	return recorder
}

func decodeJSON[T any](t *testing.T, recorder *httptest.ResponseRecorder) T {
	t.Helper()

	var result T
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response %q: %v", recorder.Body.String(), err)
	}
	return result
}

type envelope[T any] struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data T      `json:"data"`
}

func assertOK[T any](t *testing.T, recorder *httptest.ResponseRecorder) envelope[T] {
	t.Helper()

	body := decodeJSON[envelope[T]](t, recorder)
	if body.Code != response.CodeOK {
		t.Fatalf("code = %d, want %d; body = %s", body.Code, response.CodeOK, recorder.Body.String())
	}
	if body.Msg != "ok" {
		t.Fatalf("msg = %q, want %q", body.Msg, "ok")
	}
	return body
}

func assertErrorCode(t *testing.T, recorder *httptest.ResponseRecorder, wantCode int) envelope[any] {
	t.Helper()

	body := decodeJSON[envelope[any]](t, recorder)
	if body.Code != wantCode {
		t.Fatalf("code = %d, want %d; body = %s", body.Code, wantCode, recorder.Body.String())
	}
	if body.Data != nil {
		t.Fatalf("error data = %v, want nil", body.Data)
	}
	return body
}

func TestHealth(t *testing.T) {
	recorder := doRequest(t, newTestRouter(), http.MethodGet, "/health", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	body := assertOK[map[string]string](t, recorder)
	if body.Data["status"] != "ok" {
		t.Fatalf("status = %q, want %q", body.Data["status"], "ok")
	}
}

func TestUserCRUD(t *testing.T) {
	router := newTestRouter()

	recorder := doRequest(t, router, http.MethodGet, "/api/users", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("list status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if users := assertOK[[]model.User](t, recorder).Data; len(users) != 0 {
		t.Fatalf("initial users = %d, want 0", len(users))
	}

	recorder = doRequest(t, router, http.MethodPost, "/api/users", `{"name":"Alice","email":"alice@example.com"}`)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want %d; body = %s", recorder.Code, http.StatusCreated, recorder.Body.String())
	}
	created := assertOK[model.User](t, recorder).Data
	if created.ID != "user_1" || created.Name != "Alice" || created.Email != "alice@example.com" {
		t.Fatalf("unexpected created user: %+v", created)
	}
	if got := recorder.Header().Get("Location"); got != "/api/users/user_1" {
		t.Fatalf("Location = %q, want %q", got, "/api/users/user_1")
	}

	recorder = doRequest(t, router, http.MethodGet, "/api/users/"+created.ID, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("get status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := assertOK[model.User](t, recorder).Data; got.ID != created.ID {
		t.Fatalf("got user ID = %q, want %q", got.ID, created.ID)
	}

	recorder = doRequest(t, router, http.MethodPut, "/api/users/"+created.ID, `{"name":"Alice Wang","email":"alice.wang@example.com"}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("update status = %d, want %d; body = %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	updated := assertOK[model.User](t, recorder).Data
	if updated.Name != "Alice Wang" || updated.Email != "alice.wang@example.com" {
		t.Fatalf("unexpected updated user: %+v", updated)
	}
	if updated.CreatedAt != created.CreatedAt {
		t.Fatalf("CreatedAt changed from %v to %v", created.CreatedAt, updated.CreatedAt)
	}
	if updated.UpdatedAt.Before(created.UpdatedAt) {
		t.Fatalf("UpdatedAt went backwards: %v -> %v", created.UpdatedAt, updated.UpdatedAt)
	}

	recorder = doRequest(t, router, http.MethodGet, "/api/users", "")
	users := assertOK[[]model.User](t, recorder).Data
	if len(users) != 1 || users[0].Name != "Alice Wang" {
		t.Fatalf("unexpected users after update: %+v", users)
	}

	recorder = doRequest(t, router, http.MethodDelete, "/api/users/"+created.ID, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("delete status = %d, want %d; body = %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	deleted := assertOK[any](t, recorder)
	if deleted.Data != nil {
		t.Fatalf("delete data = %v, want nil", deleted.Data)
	}

	recorder = doRequest(t, router, http.MethodGet, "/api/users/"+created.ID, "")
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("get after delete status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
	if body := assertErrorCode(t, recorder, response.CodeNotFound); body.Msg != "user not found" {
		t.Fatalf("msg = %q, want %q", body.Msg, "user not found")
	}
}

func TestCreateUserInvalidRequest(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{name: "missing name", body: `{"email":"alice@example.com"}`},
		{name: "invalid email", body: `{"name":"Alice","email":"not-an-email"}`},
		{name: "malformed json", body: `{`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recorder := doRequest(t, newTestRouter(), http.MethodPost, "/api/users", tc.body)
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d; body = %s", recorder.Code, http.StatusBadRequest, recorder.Body.String())
			}
			body := assertErrorCode(t, recorder, response.CodeBadRequest)
			if body.Msg == "" {
				t.Fatalf("missing msg in %s", recorder.Body.String())
			}
		})
	}
}

func TestMissingUser(t *testing.T) {
	router := newTestRouter()
	path := "/api/users/user_404"

	cases := []struct {
		method string
		body   string
	}{
		{method: http.MethodGet},
		{method: http.MethodPut, body: `{"name":"Alice","email":"alice@example.com"}`},
		{method: http.MethodDelete},
	}

	for _, tc := range cases {
		t.Run(tc.method, func(t *testing.T) {
			recorder := doRequest(t, router, tc.method, path, tc.body)
			if recorder.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want %d; body = %s", recorder.Code, http.StatusNotFound, recorder.Body.String())
			}
			assertErrorCode(t, recorder, response.CodeNotFound)
		})
	}
}

func TestSwaggerUI(t *testing.T) {
	recorder := doRequest(t, newTestRouter(), http.MethodGet, "/swagger/index.html", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if !strings.Contains(recorder.Body.String(), "swagger-ui") {
		t.Fatalf("response does not look like Swagger UI: %.120s", recorder.Body.String())
	}
}

func TestSwaggerDoc(t *testing.T) {
	recorder := doRequest(t, newTestRouter(), http.MethodGet, "/swagger/doc.json", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	var doc struct {
		Info struct {
			Title string `json:"title"`
		} `json:"info"`
		Paths map[string]map[string]struct {
			Responses map[string]any `json:"responses"`
		} `json:"paths"`
		Definitions map[string]any `json:"definitions"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &doc); err != nil {
		t.Fatalf("decode swagger doc: %v", err)
	}

	if doc.Info.Title != "Go Web API Demo" {
		t.Fatalf("title = %q, want %q", doc.Info.Title, "Go Web API Demo")
	}
	for _, path := range []string{"/health", "/api/users", "/api/users/{id}"} {
		if _, ok := doc.Paths[path]; !ok {
			t.Fatalf("missing path %q in swagger doc", path)
		}
	}
	post, ok := doc.Paths["/api/users"]["post"]
	if !ok {
		t.Fatal("missing POST /api/users in swagger doc")
	}
	if _, ok := post.Responses["201"]; !ok {
		t.Fatal("missing 201 response for POST /api/users")
	}
	for _, name := range []string{
		"response.UserResponse",
		"response.UserListResponse",
		"response.ErrorResponse",
	} {
		if _, ok := doc.Definitions[name]; !ok {
			t.Fatalf("missing definition %q in swagger doc", name)
		}
	}
}
