package posts

import (
	"testing"
	"time"

	"example.com/app/internal/auth"
)

func TestPolicies(t *testing.T) {
	var (
		anonymous = auth.User{}
		author    = auth.User{ID: 1}
		stranger  = auth.User{ID: 2}
		admin     = auth.User{ID: 3, Admin: true}

		draft     = Post{ID: 10, AuthorID: author.ID}
		published = Post{ID: 11, AuthorID: author.ID, PublishedAt: time.Now()}
	)

	tests := []struct {
		name   string
		policy func(auth.User, Post) bool
		user   auth.User
		post   Post
		want   bool
	}{
		{"anyone views published", CanView, anonymous, published, true},
		{"anonymous can't view draft", CanView, anonymous, draft, false},
		{"stranger can't view draft", CanView, stranger, draft, false},
		{"author views own draft", CanView, author, draft, true},
		{"admin views any draft", CanView, admin, draft, true},

		{"author edits", CanEdit, author, published, true},
		{"admin edits", CanEdit, admin, published, true},
		{"stranger can't edit", CanEdit, stranger, published, false},
		{"anonymous can't edit", CanEdit, anonymous, published, false},

		{"author deletes", CanDelete, author, draft, true},
		{"stranger can't delete", CanDelete, stranger, draft, false},

		{"author publishes draft", CanPublish, author, draft, true},
		{"can't publish twice", CanPublish, author, published, false},
		{"stranger can't publish", CanPublish, stranger, draft, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.policy(tt.user, tt.post); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCanCreate(t *testing.T) {
	if CanCreate(auth.User{}) {
		t.Error("anonymous visitor can create a post")
	}
	if !CanCreate(auth.User{ID: 1}) {
		t.Error("signed-in user can't create a post")
	}
}
