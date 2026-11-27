// Package e2e drives the application in a real browser with Playwright.
//
// Each test starts the full router on a fresh database and clicks through
// it the way a person would, so Turbo, Stimulus, CSS and the server are
// checked together. The tests are behind the e2e build tag because they
// need Chromium installed:
//
//	make e2e-install  # once per machine
//	make e2e
package e2e
