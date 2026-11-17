// Package paths builds every URL in the app, so templates and handlers never
// hand-build one. Keep it in step with web/routes.go.
package paths

import "fmt"

// Root is the home page.
func Root() string { return "/" }

// SignIn is the sign-in form.
func SignIn() string { return "/sign_in" }

// SignUp is the sign-up form.
func SignUp() string { return "/sign_up" }

// SignOut signs the current user out (POST).
func SignOut() string { return "/sign_out" }

// Posts is the list of posts.
func Posts() string { return "/posts" }

// NewPost is the form for a new post.
func NewPost() string { return "/posts/new" }

// Post is one post.
func Post(id int64) string { return fmt.Sprintf("/posts/%d", id) }

// EditPost is the form for changing a post.
func EditPost(id int64) string { return Post(id) + "/edit" }

// DeletePost deletes a post (POST).
func DeletePost(id int64) string { return Post(id) + "/delete" }

// PublishPost publishes a post (POST).
func PublishPost(id int64) string { return Post(id) + "/publish" }
