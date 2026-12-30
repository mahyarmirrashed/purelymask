//go:build dashboard

package dashboard

import (
	"embed"
	"io/fs"
)

//go:embed all:build
var build embed.FS

func Files() (fs.FS, error) {
	return fs.Sub(build, "build")
}
