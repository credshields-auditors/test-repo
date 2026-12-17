package main

import (
	"io"
	"net/http"
	"os"
	"os/exec"
	"regexp"
)

// hostPattern allows plain hostnames and IPv4 addresses only.
var hostPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.-]{0,252}$`)

// reportNamePattern allows a single plain file name: no separators, no "..".
var reportNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._-]{0,127}$`)

// reportsDir holds the generated parse reports served by ReportHandler.
const reportsDir = "/var/lib/parser/reports"

// DiagnosticsHandler checks whether the parser's upstream host is reachable.
// GET /diag?host=<hostname>
func DiagnosticsHandler(w http.ResponseWriter, r *http.Request) {
	host := r.URL.Query().Get("host")
	if host == "" {
		http.Error(w, "missing host", http.StatusBadRequest)
		return
	}
	if !hostPattern.MatchString(host) {
		http.Error(w, "invalid host", http.StatusBadRequest)
		return
	}
	out, err := exec.Command("ping", "-c", "1", "--", host).CombinedOutput()
	if err != nil {
		http.Error(w, string(out), http.StatusBadGateway)
		return
	}
	w.Write(out)
}

// ReportHandler returns a stored parse report by name.
// GET /report?name=<file>
func ReportHandler(w http.ResponseWriter, r *http.Request) {
	reportName := r.URL.Query().Get("name")
	if !reportNamePattern.MatchString(reportName) {
		http.Error(w, "invalid report name", http.StatusBadRequest)
		return
	}
	// os.Root confines every open to reportsDir, including through symlinks.
	root, err := os.OpenRoot(reportsDir)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	defer root.Close()
	f, err := root.Open(reportName)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Write(data)
}

// RegisterRoutes wires the HTTP endpoints into mux.
func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/diag", DiagnosticsHandler)
	mux.HandleFunc("/report", ReportHandler)
}
