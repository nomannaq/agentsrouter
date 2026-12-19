package invitations

import (
	"net/url"
	"strings"

	"go.laravel.com/urls"
	"go.laravel.com/web"
)

const returnKey = "invitation.return"

// RememberReturn stores this invitation's path so login and email verification
// can come back to it. The path is built from the invitations.show route.
//
// A verification link opened in another browser lands on the dashboard; the
// invitation link then works directly.
func RememberReturn(r *web.Request, token string) error {
	link, err := urls.Route(r, "invitations.show", token)
	if err != nil {
		return err
	}
	parsed, err := url.Parse(link)
	if err != nil {
		return err
	}

	r.Session().Put(returnKey, parsed.Path)

	return nil
}

// PullReturn takes the stored invitation path. A value that is not one of our
// invitation paths is dropped.
func PullReturn(r *web.Request) (string, bool) {
	path, ok := r.Session().Pull[string](returnKey)
	if !ok || !strings.HasPrefix(path, "/invitations/") {
		return "", false
	}

	return path, true
}
