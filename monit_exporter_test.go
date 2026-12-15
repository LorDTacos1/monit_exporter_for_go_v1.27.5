package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

const sampleMonitXML = `<?xml version="1.0" encoding="ISO-8859-1"?>
<monit>
  <service type="5">
    <name>server-host</name>
    <status>0</status>
    <monitor>1</monitor>
  </service>
  <service type="3">
    <name>nginx</name>
    <status>0</status>
    <monitor>1</monitor>
  </service>
</monit>`

func TestParseMonitStatus(t *testing.T) {
	parsed, err := ParseMonitStatus([]byte(sampleMonitXML))
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if len(parsed.MonitServices) != 2 {
		t.Fatalf("expected 2 services, got %d", len(parsed.MonitServices))
	}
	if parsed.MonitServices[0].Name != "server-host" || parsed.MonitServices[0].Type != 5 {
		t.Errorf("unexpected first service: %+v", parsed.MonitServices[0])
	}
	if parsed.MonitServices[1].Name != "nginx" || parsed.MonitServices[1].Type != 3 {
		t.Errorf("unexpected second service: %+v", parsed.MonitServices[1])
	}
}

func TestExporterScrapeSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "admin" || pass != "secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "text/xml; charset=ISO-8859-1")
		_, _ = w.Write([]byte(sampleMonitXML))
	}))
	defer server.Close()

	cfg := &Config{
		listen_address:   "localhost:9388",
		metrics_path:     "/metrics",
		ignore_ssl:       false,
		monit_scrape_uri: server.URL,
		monit_user:       "admin",
		monit_password:   "secret",
	}

	exp, err := NewExporter(cfg)
	if err != nil {
		t.Fatalf("NewExporter failed: %v", err)
	}

	reg := prometheus.NewRegistry()
	reg.MustRegister(exp)

	expected := `
# HELP monit_exporter_up Monit status availability
# TYPE monit_exporter_up gauge
monit_exporter_up 1
# HELP monit_exporter_service_check Monit service check info
# TYPE monit_exporter_service_check gauge
monit_exporter_service_check{check_name="nginx",monitored="1",type="program with pidfile"} 0
monit_exporter_service_check{check_name="server-host",monitored="1",type="system"} 0
`
	if err := testutil.GatherAndCompare(reg, strings.NewReader(expected)); err != nil {
		t.Fatalf("metrics mismatch: %v", err)
	}
}

func TestExporterScrapeFailureSetsUpZero(t *testing.T) {
	cfg := &Config{
		listen_address:   "localhost:9388",
		metrics_path:     "/metrics",
		ignore_ssl:       false,
		monit_scrape_uri: "http://127.0.0.1:0/_status?format=xml&level=full",
	}

	exp, err := NewExporter(cfg)
	if err != nil {
		t.Fatalf("NewExporter failed: %v", err)
	}

	reg := prometheus.NewRegistry()
	reg.MustRegister(exp)

	expected := `
# HELP monit_exporter_up Monit status availability
# TYPE monit_exporter_up gauge
monit_exporter_up 0
`
	if err := testutil.GatherAndCompare(reg, strings.NewReader(expected)); err != nil {
		t.Fatalf("expected monit_exporter_up 0 on error, got: %v", err)
	}
}
