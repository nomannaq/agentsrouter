package catalog

import "strings"

// ValidKey checks the credential shape defined by the catalog.
func (a Auth) ValidKey(key []byte) bool {
	switch a.Type {
	case AuthBearer, AuthHeader, AuthQuery:
		return len(key) > 0
	case AuthBasic:
		_, _, ok := a.BasicCredentials(string(key))
		return ok
	case AuthAccount:
		return false
	default:
		return false
	}
}

// BasicCredentials splits the stored key into the two HTTP Basic fields.
func (a Auth) BasicCredentials(key string) (username, password string, ok bool) {
	switch a.Secret {
	case BasicPair:
		username, password, found := strings.Cut(key, ":")
		return username, password, found && username != "" && password != ""
	case BasicUsername:
		return key, "", key != "" && !strings.Contains(key, ":")
	case BasicPassword:
		return "", key, key != ""
	default:
		return "", "", false
	}
}
