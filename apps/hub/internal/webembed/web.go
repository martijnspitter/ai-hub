//go:build !webembed

package webembed

import "io/fs"

// Assets returns the built web app; false means this binary was built without it (no webembed tag).
func Assets() (fs.FS, bool) { return nil, false }
