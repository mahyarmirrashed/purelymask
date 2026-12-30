//go:build !dashboard

package dashboard

import (
	"errors"
	"io/fs"
)

func Files() (fs.FS, error) {
	return nil, errors.New("built without the dashboard tag")
}
