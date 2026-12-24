package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadOnly(t *testing.T) {
	for _, tc := range []struct {
		name     string
		users    []User
		readOnly bool
	}{
		{"anonymous", nil, true},
		{"account", []User{{Name: "reader", Password: "pw", ReadOnly: true}}, false},
		{"global overrides writer", []User{{Name: "writer", Password: "pw"}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			file := filepath.Join(dir, "file.txt")
			if err := os.WriteFile(file, []byte("data"), 0600); err != nil {
				t.Fatal(err)
			}
			handler, err := newHandler(Config{Dir: dir, Users: tc.users, ReadOnly: tc.readOnly})
			if err != nil {
				t.Fatal(err)
			}
			request := func(method, path string, want int) *httptest.ResponseRecorder {
				t.Helper()
				req := httptest.NewRequest(method, path, nil)
				req.Header.Set("Depth", "1")
				if len(tc.users) != 0 {
					req.SetBasicAuth(tc.users[0].Name, "pw")
				}
				resp := httptest.NewRecorder()
				handler.ServeHTTP(resp, req)
				if resp.Code != want || resp.Header().Get("WWW-Authenticate") != "" {
					t.Errorf("%s: got %d (%s), expected %d without challenge", method, resp.Code, resp.Body, want)
				}
				return resp
			}
			if allow := request("OPTIONS", "/", 200).Header().Get("Allow"); allow != "OPTIONS, GET, HEAD, PROPFIND" {
				t.Errorf("unexpected methods: %s", allow)
			}
			if body := request("PROPFIND", "/", 207).Body.String(); !strings.Contains(body, "file.txt") {
				t.Error("missing file in directory listing")
			}
			if body := request("GET", "/file.txt", 200).Body.String(); body != "data" {
				t.Errorf("unexpected file contents %q", body)
			}
			request("HEAD", "/file.txt", 200)
			for _, method := range []string{"PUT", "POST", "DELETE", "MKCOL", "COPY", "MOVE", "PROPPATCH", "LOCK", "UNLOCK", "PATCH"} {
				request(method, "/file.txt", http.StatusForbidden)
			}
			if data, err := os.ReadFile(file); err != nil || string(data) != "data" {
				t.Errorf("read-only share changed: %q, %v", data, err)
			}
		})
	}
}

func TestWriteAccess(t *testing.T) {
	users := []User{{Name: "writer", Password: "pw"}, {Name: "reader", Password: "pw", ReadOnly: true}}
	for _, tc := range []struct {
		name            string
		users           []User
		login, password string
		want            int
	}{
		{"anonymous by default", nil, "", "", 201},
		{"login required", users, "", "", 401},
		{"wrong password", users, "writer", "wrong", 401},
		{"writer", users, "writer", "pw", 201},
		{"reader", users, "reader", "pw", 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler, err := newHandler(Config{Dir: t.TempDir(), Users: tc.users})
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest("PUT", "/new", strings.NewReader("new"))
			if tc.login != "" {
				req.SetBasicAuth(tc.login, tc.password)
			}
			resp := httptest.NewRecorder()
			handler.ServeHTTP(resp, req)
			if resp.Code != tc.want {
				t.Errorf("got %d, want %d", resp.Code, tc.want)
			}
		})
	}
}
