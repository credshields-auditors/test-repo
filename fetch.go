package main

import (
	"io"
	"net/http"
)

// FetchSchemaHandler downloads a remote schema so the parser can validate input against it.
// GET /schema?url=<schema url>
func FetchSchemaHandler(w http.ResponseWriter, r *http.Request) {
	target := r.URL.Query().Get("url")
	resp, err := http.Get(target)
	if err != nil {
		http.Error(w, "fetch failed", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	io.Copy(w, resp.Body)
}
