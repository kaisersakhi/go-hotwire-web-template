// Package postsview renders the posts pages. Its presenters turn domain
// posts into what the templates show.
package postsview

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"example.com/app/internal/apperr"
	"example.com/app/internal/auth"
	"example.com/app/internal/posts"
	"example.com/app/internal/web/paths"
	"example.com/app/internal/web/turbo"
)

const excerptLength = 140

// PostView is a post as one viewer sees it: the post, plus what the viewer
// may do with it and how it should be displayed.
type PostView struct {
	posts.Post
	CanEdit    bool
	CanDelete  bool
	CanPublish bool
}

// NewPostView presents p to viewer.
func NewPostView(viewer auth.User, p posts.Post) PostView {
	return PostView{
		Post:       p,
		CanEdit:    posts.CanEdit(viewer, p),
		CanDelete:  posts.CanDelete(viewer, p),
		CanPublish: posts.CanPublish(viewer, p),
	}
}

// NewPostViews presents every post in ps to viewer.
func NewPostViews(viewer auth.User, ps []posts.Post) []PostView {
	views := make([]PostView, len(ps))
	for i, p := range ps {
		views[i] = NewPostView(viewer, p)
	}
	return views
}

// DOMID is the element ID shared by the post's list row and its frame.
func (v PostView) DOMID() string { return domID(v.ID) }

// Path is the post's URL.
func (v PostView) Path() string { return paths.Post(v.ID) }

// Status is "Published" or "Draft".
func (v PostView) Status() string {
	if v.IsPublished() {
		return "Published"
	}
	return "Draft"
}

// StatusClass is the CSS class for the status badge.
func (v PostView) StatusClass() string {
	if v.IsPublished() {
		return "badge-published"
	}
	return "badge-draft"
}

// Byline describes when the post was published.
func (v PostView) Byline() string {
	if !v.IsPublished() {
		return "Not yet published"
	}
	return "Published " + v.PublishedAt.Format("January 2, 2006")
}

// Excerpt is the start of the body, cut at a word boundary.
func (v PostView) Excerpt() string {
	body := strings.Join(strings.Fields(v.Body), " ")

	if utf8.RuneCountInString(body) <= excerptLength {
		return body
	}

	cut := string([]rune(body)[:excerptLength])

	if i := strings.LastIndex(cut, " "); i > 0 {
		cut = cut[:i]
	}

	return cut + "…"
}

// Paragraphs splits the body on blank lines.
func (v PostView) Paragraphs() []string {
	var paras []string
	for para := range strings.SplitSeq(strings.ReplaceAll(v.Body, "\r\n", "\n"), "\n\n") {
		if para = strings.TrimSpace(para); para != "" {
			paras = append(paras, para)
		}
	}
	return paras
}

// Form is what the new and edit pages show.
type Form struct {
	PostID int64 // zero for a new post
	Input  posts.Input
	Errors apperr.ValidationErrors
}

// NewForm returns the form for a new post.
func NewForm(in posts.Input, errs apperr.ValidationErrors) Form {
	return Form{Input: in, Errors: errs}
}

// EditForm returns the form for changing post id.
func EditForm(id int64, in posts.Input, errs apperr.ValidationErrors) Form {
	return Form{PostID: id, Input: in, Errors: errs}
}

// Action is the URL the form submits to.
func (f Form) Action() string {
	if f.PostID == 0 {
		return paths.Posts()
	}
	return paths.Post(f.PostID)
}

// Method is the HTTP method the form sends: POST to create, PATCH to update.
func (f Form) Method() string {
	if f.PostID == 0 {
		return http.MethodPost
	}
	return http.MethodPatch
}

// SubmitLabel is the text on the submit button.
func (f Form) SubmitLabel() string {
	if f.PostID == 0 {
		return "Create post"
	}
	return "Save changes"
}

// DOMID is the frame the edit form renders in.
func (f Form) DOMID() string { return domID(f.PostID) }

func domID(id int64) string { return turbo.DOMID("post", id) }
