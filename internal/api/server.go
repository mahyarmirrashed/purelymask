package api

import (
	"net/http"
	"time"
)

const readHeaderTimeout = 5 * time.Second

func Serve(listenAddress string, handler http.Handler) error {
	server := &http.Server{
		Addr:              listenAddress,
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	return server.ListenAndServe()
}
