package web_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"example.com/app/internal/auth"
	"example.com/app/internal/database"
	"example.com/app/internal/posts"
	"example.com/app/internal/testdb"
	"example.com/app/internal/web"
	"example.com/app/internal/web/session"
)

// client is a browser-like test client: it keeps cookies and does not
// follow redirects, so tests can assert on them.
type client struct {
	t      *testing.T
	server *httptest.Server
	http   *http.Client
}

func newClient(t *testing.T) *client {
	t.Helper()
	db := testdb.New(t)
	handler := web.NewRouter(web.Deps{
		Logger:   slog.New(slog.DiscardHandler),
		Sessions: session.New(database.SessionStore(db), time.Hour, false),
		Users:    auth.NewService(db),
		Posts:    posts.NewService(db, testdb.Queue(t, db)),
	})
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &client{t: t, server: server, http: &http.Client{
		Jar:           jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (c *client) do(method, path string, form url.Values, accept string) (*http.Response, string) {
	c.t.Helper()
	req, err := http.NewRequestWithContext(c.t.Context(), method, c.server.URL+path, strings.NewReader(form.Encode()))
	if err != nil {
		c.t.Fatal(err)
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	return resp, string(body)
}

func (c *client) get(path string) (*http.Response, string) {
	return c.do(http.MethodGet, path, nil, "")
}

func (c *client) post(path string, form url.Values) (*http.Response, string) {
	return c.do(http.MethodPost, path, form, "")
}

func assertStatus(t *testing.T, resp *http.Response, want int) {
	t.Helper()
	if resp.StatusCode != want {
		t.Fatalf("%s %s: status %d, want %d", resp.Request.Method, resp.Request.URL.Path, resp.StatusCode, want)
	}
}

func assertRedirect(t *testing.T, resp *http.Response, location string) {
	t.Helper()
	assertStatus(t, resp, http.StatusSeeOther)
	if got := resp.Header.Get("Location"); got != location {
		t.Fatalf("redirected to %q, want %q", got, location)
	}
}

func TestSignedOutVisitorIsSentToSignIn(t *testing.T) {
	c := newClient(t)
	resp, _ := c.get("/posts/new")
	assertRedirect(t, resp, "/sign_in")
}

func TestSignUpValidationRendersUnprocessable(t *testing.T) {
	c := newClient(t)
	resp, body := c.post("/sign_up", url.Values{"email": {"not-an-email"}, "password": {"short"}})
	assertStatus(t, resp, http.StatusUnprocessableEntity)
	if !strings.Contains(body, "is not a valid email address") {
		t.Error("validation message missing from page")
	}
}

func TestPostLifecycle(t *testing.T) {
	c := newClient(t)

	resp, _ := c.post("/sign_up", url.Values{"email": {"ada@example.com"}, "password": {"correct horse battery"}})
	assertRedirect(t, resp, "/")

	resp, body := c.post("/posts", url.Values{"title": {""}, "body": {""}})
	assertStatus(t, resp, http.StatusUnprocessableEntity)
	if !strings.Contains(body, "can&#39;t be blank") {
		t.Error("blank-field message missing from page")
	}

	resp, _ = c.post("/posts", url.Values{"title": {"Hello"}, "body": {"First post."}})
	assertRedirect(t, resp, "/posts/1")

	resp, body = c.get("/posts/1")
	assertStatus(t, resp, http.StatusOK)
	for _, want := range []string{"Hello", "Post created.", `<turbo-frame id="post_1">`} {
		if !strings.Contains(body, want) {
			t.Errorf("show page is missing %q", want)
		}
	}

	resp, body = c.do(http.MethodPost, "/posts/1/publish", url.Values{}, "text/vnd.turbo-stream.html, text/html")
	assertStatus(t, resp, http.StatusOK)
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/vnd.turbo-stream.html") {
		t.Errorf("content type %q, want a Turbo Stream", ct)
	}
	if !strings.Contains(body, `<turbo-stream action="replace" target="post_1">`) {
		t.Errorf("stream does not replace post_1:\n%s", body)
	}

	resp, _ = c.post("/sign_out", url.Values{})
	assertRedirect(t, resp, "/")

	resp, body = c.get("/posts")
	assertStatus(t, resp, http.StatusOK)
	if !strings.Contains(body, "Hello") {
		t.Error("published post is not visible after signing out")
	}

	resp, _ = c.get("/posts/999")
	assertStatus(t, resp, http.StatusNotFound)
}
