package posts_test

import (
	"errors"
	"testing"

	"github.com/riverqueue/river"

	"example.com/app/internal/apperr"
	"example.com/app/internal/auth"
	"example.com/app/internal/posts"
	"example.com/app/internal/testdb"
)

func setup(t *testing.T) (*posts.Service, auth.User, auth.User) {
	t.Helper()
	db := testdb.New(t)
	users := auth.NewService(db)

	signUp := func(email string) auth.User {
		u, err := users.SignUp(t.Context(), auth.SignUpInput{Email: email, Password: "correct horse battery"})
		if err != nil {
			t.Fatalf("sign up %s: %v", email, err)
		}
		return u
	}
	return posts.NewService(db, testdb.Queue(t, db)), signUp("author@example.com"), signUp("stranger@example.com")
}

func TestCreateValidates(t *testing.T) {
	svc, author, _ := setup(t)

	_, err := svc.Create(t.Context(), author, posts.Input{Title: "", Body: ""})

	verrs, ok := errors.AsType[apperr.ValidationErrors](err)
	if !ok {
		t.Fatalf("got error %v, want ValidationErrors", err)
	}
	for _, field := range []string{"title", "body"} {
		if verrs[field] == "" {
			t.Errorf("no error for %s", field)
		}
	}
}

func TestDraftsAreHiddenFromOthers(t *testing.T) {
	svc, author, stranger := setup(t)
	draft, err := svc.Create(t.Context(), author, posts.Input{Title: "Draft", Body: "Secret"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := svc.Get(t.Context(), stranger, draft.ID); !errors.Is(err, apperr.ErrNotFound) {
		t.Errorf("stranger got %v, want ErrNotFound", err)
	}
	list, err := svc.List(t.Context(), stranger)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Errorf("stranger sees %d posts, want 0", len(list))
	}
}

func TestUpdateIsForbiddenForOthers(t *testing.T) {
	svc, author, stranger := setup(t)
	p, err := svc.Create(t.Context(), author, posts.Input{Title: "Hello", Body: "World"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Publish(t.Context(), author, p.ID); err != nil {
		t.Fatal(err)
	}

	_, err = svc.Update(t.Context(), stranger, p.ID, posts.Input{Title: "Hacked", Body: "!"})
	if !errors.Is(err, apperr.ErrForbidden) {
		t.Errorf("got %v, want ErrForbidden", err)
	}
}

func TestPublishEnqueuesJob(t *testing.T) {
	db := testdb.New(t)
	queue := testdb.Queue(t, db)
	author, err := auth.NewService(db).SignUp(t.Context(), auth.SignUpInput{Email: "a@example.com", Password: "correct horse battery"})
	if err != nil {
		t.Fatal(err)
	}
	svc := posts.NewService(db, queue)
	p, err := svc.Create(t.Context(), author, posts.Input{Title: "Hello", Body: "World"})
	if err != nil {
		t.Fatal(err)
	}

	published, err := svc.Publish(t.Context(), author, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !published.IsPublished() {
		t.Error("post is not published")
	}

	res, err := queue.JobList(t.Context(), river.NewJobListParams().Kinds(posts.PublishedArgs{}.Kind()))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Jobs) != 1 {
		t.Fatalf("got %d published jobs, want 1", len(res.Jobs))
	}

	if _, err := svc.Publish(t.Context(), author, p.ID); !errors.Is(err, apperr.ErrForbidden) {
		t.Errorf("publishing twice: got %v, want ErrForbidden", err)
	}
}
