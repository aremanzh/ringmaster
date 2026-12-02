// Package assets holds the files that are compiled into the binaries.
package assets

import _ "embed"

// Icon is the application icon as a Windows .ico with sizes from 16 to 256
// pixels. The desktop app uses it for its notification-area icon.
//
//go:embed icon/ringmaster.ico
var Icon []byte
