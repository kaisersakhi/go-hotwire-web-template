//go:build e2e

package e2e_test

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/mxschmitt/playwright-go"

	"example.com/app/internal/auth"
	"example.com/app/internal/database"
	"example.com/app/internal/posts"
	"example.com/app/internal/testdb"
	"example.com/app/internal/web"
	"example.com/app/internal/web/session"
)

// headed shows the browser while tests run, which helps when writing or
// debugging one: make e2e HEADED=1, or go test -tags e2e ./internal/web/e2e -args -headed.
var headed = flag.Bool("headed", false, "show the browser while tests run")

// browser is shared by every test in the package; each test gets its own
// context (cookies, storage) from newPage, so tests stay isolated.
var browser playwright.Browser

// expect holds Playwright's web-first assertions, which retry until the
// page matches or the timeout passes. Use them instead of reading the DOM
// and comparing by hand, so tests never race Turbo or Stimulus.
var expect = playwright.NewPlaywrightAssertions(5000)

func TestMain(m *testing.M) {
	flag.Parse()
	os.Exit(run(m))
}

func run(m *testing.M) int {
	pw, err := playwright.Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "start playwright (run `make e2e-install` first):", err)
		return 1
	}
	defer pw.Stop()

	browser, err = pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(!*headed),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "launch chromium (run `make e2e-install` first):", err)
		return 1
	}
	defer browser.Close()

	return m.Run()
}

// newPage starts the application on a fresh database and returns a page in
// a new browser context pointed at it. Relative URLs in Goto resolve
// against the server, so tests write page.Goto("/posts").
func newPage(t *testing.T) playwright.Page {
	t.Helper()

	db := testdb.New(t)
	server := httptest.NewServer(web.NewRouter(web.Deps{
		Logger:   slog.New(slog.DiscardHandler),
		Sessions: session.New(database.SessionStore(db), time.Hour, false),
		Users:    auth.NewService(db),
		Posts:    posts.NewService(db, testdb.Queue(t, db)),
	}))
	t.Cleanup(server.Close)

	ctx, err := browser.NewContext(playwright.BrowserNewContextOptions{
		BaseURL: playwright.String(server.URL),
	})
	if err != nil {
		t.Fatalf("new browser context: %v", err)
	}
	t.Cleanup(func() { ctx.Close() })

	page, err := ctx.NewPage()
	if err != nil {
		t.Fatalf("new page: %v", err)
	}
	return page
}

// must fails the test if err is not nil. It keeps each browser step on one
// line: must(t, page.GetByRole(...).Click()).
func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// visit opens path and fails the test if the page does not load.
func visit(t *testing.T, page playwright.Page, path string) {
	t.Helper()
	if _, err := page.Goto(path); err != nil {
		t.Fatalf("visit %s: %v", path, err)
	}
}

// button finds a button by its accessible name.
func button(page playwright.Page, name string) playwright.Locator {
	return page.GetByRole("button", playwright.PageGetByRoleOptions{Name: name, Exact: playwright.Bool(true)})
}

// link finds a link by its accessible name.
func link(page playwright.Page, name string) playwright.Locator {
	return page.GetByRole("link", playwright.PageGetByRoleOptions{Name: name, Exact: playwright.Bool(true)})
}

// field finds a form control by its label.
func field(page playwright.Page, label string) playwright.Locator {
	return page.GetByLabel(label, playwright.PageGetByLabelOptions{Exact: playwright.Bool(true)})
}

// signUp creates an account through the sign-up form and waits until the
// user is signed in.
func signUp(t *testing.T, page playwright.Page, email string) {
	t.Helper()
	visit(t, page, "/sign_up")
	must(t, field(page, "Email").Fill(email))
	must(t, field(page, "Password").Fill("correct horse battery"))
	must(t, button(page, "Sign up").Click())
	must(t, expect.Locator(page.GetByText(email)).ToBeVisible())
}
