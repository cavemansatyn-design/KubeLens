package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kubelens/kubelens/internal/server"
)

func TestAnalyzeAPI(t *testing.T) {
	srv, err := server.New("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	body := `{"manifest":"apiVersion: v1\nkind: Pod\nmetadata:\n  name: demo\nspec:\n  containers:\n    - name: app\n      image: app:1\n"}`
	req := httptest.NewRequest(http.MethodPost, "/api/analyze", strings.NewReader(body))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Report struct {
			Summary struct {
				Total int `json:"total"`
			} `json:"summary"`
		} `json:"report"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Report.Summary.Total == 0 {
		t.Fatal("expected checks")
	}
}

func TestAnalyzeManifestWithPolicy(t *testing.T) {
	manifest := `apiVersion: v1
kind: Pod
metadata:
  name: demo
spec:
  hostNetwork: true
  containers:
    - name: app
      image: app:1
`
	policyYAML := `apiVersion: kubelens.dev/v1alpha1
kind: Policy
metadata:
  name: test
spec:
  checks:
    - name: no-host-network
      expression: '!(has(object.spec.hostNetwork) && object.spec.hostNetwork == true)'
      severity: error
      message: no host network
`
	report, err := server.AnalyzeManifest(context.Background(), manifest, policyYAML)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, c := range report.Checks {
		if c.ID == "policy.no-host-network" && c.Status == "fail" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected policy failure")
	}
}

func TestHealthEndpoint(t *testing.T) {
	srv, err := server.New("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestUIIndex(t *testing.T) {
	srv, err := server.New("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "KubeLens") {
		t.Fatal("expected UI content")
	}
}
