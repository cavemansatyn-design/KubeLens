package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/kubelens/kubelens/internal/analysis"
	"github.com/kubelens/kubelens/internal/input"
	"github.com/kubelens/kubelens/internal/model"
	"github.com/kubelens/kubelens/internal/policy"
)

// Server exposes the KubeLens web UI and analysis API.
type Server struct {
	engine *analysis.Engine
	static fs.FS
	addr   string
}

// New creates a web server on the given listen address.
func New(addr string) (*Server, error) {
	staticRoot, err := fs.Sub(staticFiles, "static")
	if err != nil {
		return nil, err
	}
	return &Server{
		engine: analysis.NewEngine(),
		static: staticRoot,
		addr:   addr,
	}, nil
}

// Handler returns the HTTP handler for tests and custom servers.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("POST /api/analyze", s.handleAnalyze)
	mux.Handle("/", http.FileServer(http.FS(s.static)))
	return withCORS(mux)
}

// ListenAndServe starts the HTTP server.
func (s *Server) ListenAndServe() error {
	srv := &http.Server{
		Addr:              s.addr,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	return srv.ListenAndServe()
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"version": model.ToolVersion,
	})
}

type analyzeRequest struct {
	Manifest string `json:"manifest"`
	Policy   string `json:"policy,omitempty"`
}

type analyzeResponse struct {
	Report *model.AnalysisReport `json:"report,omitempty"`
	Error  string                `json:"error,omitempty"`
}

func (s *Server) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, analyzeResponse{Error: "failed to read request body"})
		return
	}

	var req analyzeRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, analyzeResponse{Error: "invalid JSON request"})
		return
	}
	if strings.TrimSpace(req.Manifest) == "" {
		writeJSON(w, http.StatusBadRequest, analyzeResponse{Error: "manifest is required"})
		return
	}

	pod, err := input.ParsePod([]byte(req.Manifest))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, analyzeResponse{Error: err.Error()})
		return
	}

	opts := analysis.Options{}
	if strings.TrimSpace(req.Policy) != "" {
		pol, err := policy.Parse([]byte(req.Policy))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, analyzeResponse{Error: fmt.Sprintf("policy: %v", err)})
			return
		}
		opts.Policies = []*policy.Policy{pol}
	}

	report, err := s.engine.Analyze(r.Context(), pod, opts)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, analyzeResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, analyzeResponse{Report: report})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// AnalyzeManifest is a helper for tests and programmatic use.
func AnalyzeManifest(ctx context.Context, manifest, policyYAML string) (*model.AnalysisReport, error) {
	pod, err := input.ParsePod([]byte(manifest))
	if err != nil {
		return nil, err
	}
	opts := analysis.Options{}
	if strings.TrimSpace(policyYAML) != "" {
		pol, err := policy.Parse([]byte(policyYAML))
		if err != nil {
			return nil, err
		}
		opts.Policies = []*policy.Policy{pol}
	}
	return analysis.NewEngine().Analyze(ctx, pod, opts)
}
