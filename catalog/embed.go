// Package catalogdata embeds the provider definitions shipped with the server.
package catalogdata

import "embed"

//go:embed *.yaml
var Files embed.FS
