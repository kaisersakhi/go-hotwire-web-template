package handlers

import (
	"errors"
	"net/http"

	"example.com/app/internal/apperr"
	"example.com/app/internal/auth"
	"example.com/app/internal/posts"
	"example.com/app/internal/web/paths"
	"example.com/app/internal/web/turbo"
	"example.com/app/internal/web/views/postsview"
)

// Posts handles the posts resource.
type Posts struct {
	*Base
	posts *posts.Service
}

// NewPosts returns the posts handlers.
func NewPosts(b *Base, svc *posts.Service) *Posts {
	return &Posts{Base: b, posts: svc}
}

// Index lists the posts the current user may see.
func (h *Posts) Index(w http.ResponseWriter, r *http.Request) error {
	u := auth.CurrentUser(r.Context())
	list, err := h.posts.List(r.Context(), u)
	if err != nil {
		return err
	}
	page := postsview.Index(h.Page(r, "Posts"), postsview.NewPostViews(u, list), posts.CanCreate(u))
	return h.Render(w, r, http.StatusOK, page)
}

// Show displays one post.
func (h *Posts) Show(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}

	u := auth.CurrentUser(r.Context())
	p, err := h.posts.Get(r.Context(), u, id)

	if err != nil {
		return err
	}
	return h.Render(w, r, http.StatusOK, postsview.Show(h.Page(r, p.Title), postsview.NewPostView(u, p)))
}

// New shows the form for a new post.
func (h *Posts) New(w http.ResponseWriter, r *http.Request) error {
	return h.Render(w, r, http.StatusOK, postsview.New(h.Page(r, "New post"), postsview.NewForm(posts.Input{}, nil)))
}

// Create saves a new post.
func (h *Posts) Create(w http.ResponseWriter, r *http.Request) error {
	in := postInput(r)
	p, err := h.posts.Create(r.Context(), auth.CurrentUser(r.Context()), in)

	if verrs, ok := errors.AsType[apperr.ValidationErrors](err); ok {
		page := postsview.New(h.Page(r, "New post"), postsview.NewForm(in, verrs))
		return h.Render(w, r, http.StatusUnprocessableEntity, page)
	}

	if err != nil {
		return err
	}

	return h.Redirect(w, r, paths.Post(p.ID), "Post created.")
}

// Edit shows the form for changing a post. On the show page it loads inside
// the post's Turbo Frame, so editing happens in place.
func (h *Posts) Edit(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	p, err := h.posts.GetForEdit(r.Context(), auth.CurrentUser(r.Context()), id)
	if err != nil {
		return err
	}
	in := posts.Input{Title: p.Title, Body: p.Body}
	return h.Render(w, r, http.StatusOK, postsview.Edit(h.Page(r, "Edit post"), postsview.EditForm(id, in, nil)))
}

// Update saves changes to a post.
func (h *Posts) Update(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	in := postInput(r)
	_, err = h.posts.Update(r.Context(), auth.CurrentUser(r.Context()), id, in)
	if verrs, ok := errors.AsType[apperr.ValidationErrors](err); ok {
		page := postsview.Edit(h.Page(r, "Edit post"), postsview.EditForm(id, in, verrs))
		return h.Render(w, r, http.StatusUnprocessableEntity, page)
	}
	if err != nil {
		return err
	}
	// No flash: inside a Turbo Frame only the frame is swapped, so a flash
	// would never be seen.
	return h.Redirect(w, r, paths.Post(id), "")
}

// Delete removes a post.
func (h *Posts) Delete(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)

	if err != nil {
		return err
	}

	if err := h.posts.Delete(r.Context(), auth.CurrentUser(r.Context()), id); err != nil {
		return err
	}

	return h.Redirect(w, r, paths.Posts(), "Post deleted.")
}

// Publish publishes a draft. Turbo requests get a stream that replaces the
// post's row in the list; other clients are redirected.
func (h *Posts) Publish(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)

	if err != nil {
		return err
	}

	u := auth.CurrentUser(r.Context())
	p, err := h.posts.Publish(r.Context(), u, id)

	if err != nil {
		return err
	}

	if turbo.WantsStream(r) {
		view := postsview.NewPostView(u, p)

		return turbo.Stream(w, r, turbo.Replace(view.DOMID(), postsview.Row(view)))
	}

	return h.Redirect(w, r, paths.Post(p.ID), "Post published.")
}

func postInput(r *http.Request) posts.Input {
	return posts.Input{
		Title: r.PostFormValue("title"),
		Body:  r.PostFormValue("body"),
	}
}
