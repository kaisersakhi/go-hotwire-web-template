//go:build e2e

package e2e_test

import (
	"regexp"
	"testing"
)

func TestSignUpSignOutAndSignIn(t *testing.T) {
	page := newPage(t)

	visit(t, page, "/")
	must(t, link(page, "Sign up").Click())
	must(t, field(page, "Email").Fill("ada@example.com"))
	must(t, field(page, "Password").Fill("correct horse battery"))
	must(t, button(page, "Sign up").Click())
	must(t, expect.Locator(page.GetByRole("status")).ToContainText("Welcome! Your account is ready."))
	must(t, expect.Locator(page.GetByText("ada@example.com")).ToBeVisible())

	must(t, button(page, "Sign out").Click())
	must(t, expect.Locator(page.GetByRole("status")).ToContainText("Signed out."))
	must(t, expect.Locator(link(page, "Sign in")).ToBeVisible())

	must(t, link(page, "Sign in").Click())
	must(t, field(page, "Email").Fill("ada@example.com"))
	must(t, field(page, "Password").Fill("correct horse battery"))
	must(t, button(page, "Sign in").Click())
	must(t, expect.Locator(page.GetByRole("status")).ToContainText("Signed in."))
}

func TestSignUpShowsValidationErrors(t *testing.T) {
	page := newPage(t)

	visit(t, page, "/sign_up")
	// The browser's own checks would stop the submit before the server sees it.
	_, err := field(page, "Email").Evaluate("el => el.type = 'text'", nil)
	must(t, err)
	must(t, field(page, "Email").Fill("not-an-email"))
	must(t, field(page, "Password").Fill("short"))
	must(t, button(page, "Sign up").Click())

	// Turbo renders a 422 response in place; a 200 would be ignored.
	must(t, expect.Locator(page.GetByRole("alert")).ToHaveText("Please fix the highlighted fields."))
	must(t, expect.Locator(page.GetByText("is not a valid email address")).ToBeVisible())
	must(t, expect.Locator(field(page, "Email")).ToHaveAttribute("aria-invalid", "true"))
}

func TestSignInWithWrongPasswordShowsAnError(t *testing.T) {
	page := newPage(t)
	signUp(t, page, "ada@example.com")
	must(t, button(page, "Sign out").Click())

	visit(t, page, "/sign_in")
	must(t, field(page, "Email").Fill("ada@example.com"))
	must(t, field(page, "Password").Fill("wrong password"))
	must(t, button(page, "Sign in").Click())

	must(t, expect.Locator(page.GetByRole("alert")).ToBeVisible())
	must(t, expect.Page(page).ToHaveURL(regexp.MustCompile(`/sign_in$`)))
}

func TestSignedOutVisitorIsSentToSignIn(t *testing.T) {
	page := newPage(t)

	visit(t, page, "/posts/new")
	must(t, expect.Page(page).ToHaveURL(regexp.MustCompile(`/sign_in$`)))
	must(t, expect.Locator(page.GetByRole("status")).ToContainText("Please sign in to continue."))
}
