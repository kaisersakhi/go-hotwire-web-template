package posts

import "example.com/app/internal/auth"

// CanView reports whether u may see p. Anyone may see a published post;
// drafts are visible to their author and admins.
func CanView(u auth.User, p Post) bool {
	return p.IsPublished() || isAuthorOrAdmin(u, p)
}

// CanCreate reports whether u may write a new post.
func CanCreate(u auth.User) bool {
	return u.IsSignedIn()
}

// CanEdit reports whether u may change p.
func CanEdit(u auth.User, p Post) bool {
	return isAuthorOrAdmin(u, p)
}

// CanDelete reports whether u may delete p.
func CanDelete(u auth.User, p Post) bool {
	return isAuthorOrAdmin(u, p)
}

// CanPublish reports whether u may publish p. A post is published once.
func CanPublish(u auth.User, p Post) bool {
	return isAuthorOrAdmin(u, p) && !p.IsPublished()
}

func isAuthorOrAdmin(u auth.User, p Post) bool {
	return u.IsSignedIn() && (u.Admin || u.ID == p.AuthorID)
}
