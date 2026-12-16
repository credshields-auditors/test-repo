package main

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
)

// hostPattern allows plain hostnames and IPv4 addresses only.
var hostPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.-]{0,252}$`)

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
	name := r.URL.Query().Get("name")
	data, err := os.ReadFile(filepath.Join(reportsDir, name))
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
package main

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
)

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
	out, err := exec.Command("sh", "-c", "ping -c 1 "+host).CombinedOutput()
	if err != nil {
		http.Error(w, string(out), http.StatusBadGateway)
		return
	}
	w.Write(out)
}

// ReportHandler returns a stored parse report by name.
// GET /report?name=<file>
func ReportHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	data, err := os.ReadFile(filepath.Join(reportsDir, name))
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
