package main

import (
	"errors"
	"io"
	"net/http"
	"net/url"
)

// allowedSchemaHosts are the only hosts schemas may be fetched from.
var allowedSchemaHosts = map[string]bool{
	"schemas.credshields.dev": true,
	"json.schemastore.org":    true,
}

// schemaClient refuses redirects that leave the allowed hosts.
var schemaClient = &http.Client{
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if !allowedSchemaURL(req.URL) {
			return errors.New("redirect to a host that is not allowed")
		}
		return nil
	},
}

func allowedSchemaURL(u *url.URL) bool {
	return u.Scheme == "https" && u.Port() == "" && allowedSchemaHosts[u.Hostname()]
}

// FetchSchemaHandler downloads a remote schema so the parser can validate input against it.
// GET /schema?url=<schema url>
func FetchSchemaHandler(w http.ResponseWriter, r *http.Request) {
	target, err := url.Parse(r.URL.Query().Get("url"))
	if err != nil || !allowedSchemaURL(target) {
		http.Error(w, "schema host not allowed", http.StatusBadRequest)
		return
	}
	resp, err := schemaClient.Get(target.String())
	if err != nil {
		http.Error(w, "fetch failed", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	// Never let the browser guess the type of fetched content.
	w.Header().Set("Content-Type", "application/schema+json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	io.Copy(w, resp.Body)
}
