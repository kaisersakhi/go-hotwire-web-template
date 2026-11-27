//go:build e2e

package e2e_test

import (
	"regexp"
	"testing"

	"github.com/mxschmitt/playwright-go"
)

func TestCreatePost(t *testing.T) {
	page := newPage(t)
	signUp(t, page, "ada@example.com")

	visit(t, page, "/posts")
	must(t, link(page, "New post").Click())

	// Submitting blank shows every field's error without losing the page.
	must(t, button(page, "Create post").Click())
	must(t, expect.Locator(page.GetByRole("alert")).ToHaveText("Please fix the highlighted fields."))
	must(t, expect.Locator(page.GetByText("Title can't be blank")).ToBeVisible())

	must(t, field(page, "Title").Fill("Hello"))
	must(t, field(page, "Body").Fill("First post."))
	must(t, button(page, "Create post").Click())

	must(t, expect.Page(page).ToHaveURL(regexp.MustCompile(`/posts/1$`)))
	must(t, expect.Locator(page.GetByRole("heading", playwright.PageGetByRoleOptions{Name: "Hello"})).ToBeVisible())
	must(t, expect.Locator(page.GetByRole("status")).ToContainText("Post created."))
}

func TestFlashCanBeDismissed(t *testing.T) {
	page := newPage(t)
	signUp(t, page, "ada@example.com")

	// The flash Stimulus controller removes the message on click.
	flash := page.GetByRole("status")
	must(t, expect.Locator(flash).ToBeVisible())
	must(t, button(page, "Dismiss").Click())
	must(t, expect.Locator(flash).ToHaveCount(0))
}

func TestEditPostInPlace(t *testing.T) {
	page := newPage(t)
	signUp(t, page, "ada@example.com")
	createPost(t, page, "Hello", "First post.")

	// The edit form loads inside the post's Turbo Frame, so the URL stays
	// on the show page.
	must(t, link(page, "Edit").Click())
	must(t, expect.Locator(page.GetByRole("heading", playwright.PageGetByRoleOptions{Name: "Edit post"})).ToBeVisible())
	must(t, expect.Page(page).ToHaveURL(regexp.MustCompile(`/posts/1$`)))

	must(t, field(page, "Title").Fill("Hello again"))
	must(t, button(page, "Save changes").Click())
	must(t, expect.Locator(page.GetByRole("heading", playwright.PageGetByRoleOptions{Name: "Hello again"})).ToBeVisible())
}

func TestPublishPostFromList(t *testing.T) {
	page := newPage(t)
	signUp(t, page, "ada@example.com")
	createPost(t, page, "Hello", "First post.")

	visit(t, page, "/posts")
	row := page.Locator("#post_1")
	must(t, expect.Locator(row).ToContainText("Draft"))

	// Publishing answers with a Turbo Stream that replaces only this row.
	must(t, row.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Publish"}).Click())
	must(t, expect.Locator(row).ToContainText("Published"))
	must(t, expect.Locator(row.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Publish"})).ToHaveCount(0))
	must(t, expect.Page(page).ToHaveURL(regexp.MustCompile(`/posts$`)))
}

func TestDeletePostAsksForConfirmation(t *testing.T) {
	page := newPage(t)
	signUp(t, page, "ada@example.com")
	createPost(t, page, "Doomed", "Short-lived.")

	// Turbo shows data-turbo-confirm as a native dialog.
	var message string
	page.OnDialog(func(d playwright.Dialog) {
		message = d.Message()
		d.Accept()
	})
	must(t, button(page, "Delete post").Click())

	must(t, expect.Page(page).ToHaveURL(regexp.MustCompile(`/posts$`)))
	must(t, expect.Locator(page.GetByRole("status")).ToContainText("Post deleted."))
	must(t, expect.Locator(page.GetByText("No posts yet.")).ToBeVisible())
	if message != "Delete this post?" {
		t.Errorf("confirm dialog said %q, want %q", message, "Delete this post?")
	}
}

// createPost writes a draft through the new-post form and waits for its
// show page.
func createPost(t *testing.T, page playwright.Page, title, body string) {
	t.Helper()
	visit(t, page, "/posts/new")
	must(t, field(page, "Title").Fill(title))
	must(t, field(page, "Body").Fill(body))
	must(t, button(page, "Create post").Click())
	must(t, expect.Locator(page.GetByRole("status")).ToContainText("Post created."))
}
