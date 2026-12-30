package api

import (
	"io/fs"
	"net/http"
	"strings"
)

const dashboardPath = "/dashboard"

func handleDashboardRedirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, dashboardPath+"/", http.StatusMovedPermanently)
}

func newDashboardHandler(files fs.FS) http.HandlerFunc {
	fileServer := http.StripPrefix(dashboardPath, http.FileServerFS(files))

	return func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, dashboardPath+"/")

		info, err := fs.Stat(files, name)
		if err != nil || info.IsDir() {
			r.URL.Path = dashboardPath + "/"
		}

		fileServer.ServeHTTP(w, r)
	}
}
