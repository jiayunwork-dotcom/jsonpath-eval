package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"jsonpath-eval/internal/eval"
	"jsonpath-eval/internal/lexer"
	"jsonpath-eval/internal/parser"
)

type Config struct {
	Addr string
}

func New(cfg Config) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/api/query", handleQuery)
	mux.HandleFunc("/api/batch", handleBatch)
	mux.HandleFunc("/api/parse", handleParse)
	return mux
}

func ListenAndServe(cfg Config) error {
	mux := New(cfg)
	return http.ListenAndServe(cfg.Addr, mux)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

type queryRequest struct {
	Path string `json:"path"`
	Doc  any    `json:"doc"`
}

func handleQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req queryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if req.Path == "" {
		httpError(w, http.StatusBadRequest, "path is empty")
		return
	}
	if req.Doc == nil {
		httpError(w, http.StatusBadRequest, "doc is null")
		return
	}
	tokens, err := lexer.Tokenize(req.Path)
	if err != nil {
		httpError(w, http.StatusBadRequest, "path parse error: "+err.Error())
		return
	}
	q, err := parser.Parse(tokens)
	if err != nil {
		httpError(w, http.StatusBadRequest, "path parse error: "+err.Error())
		return
	}
	results, err := eval.Eval(q, req.Doc)
	if err != nil {
		httpError(w, http.StatusBadRequest, "eval error: "+err.Error())
		return
	}
	results = HoldAPIFilter(results)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"path":    req.Path,
		"count":   len(results),
		"results": results,
	})
}

type batchRequest struct {
	Paths []string `json:"paths"`
	Doc   any      `json:"doc"`
}

type batchResult struct {
	Path    string `json:"path"`
	Count   int    `json:"count"`
	Results []any  `json:"results,omitempty"`
	Error   string `json:"error,omitempty"`
}

func handleBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req batchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if len(req.Paths) == 0 {
		httpError(w, http.StatusBadRequest, "paths array is empty")
		return
	}
	if req.Doc == nil {
		httpError(w, http.StatusBadRequest, "doc is null")
		return
	}
	results := make([]batchResult, len(req.Paths))
	for i, p := range req.Paths {
		br := batchResult{Path: p}
		tokens, err := lexer.Tokenize(p)
		if err != nil {
			br.Error = "parse: " + err.Error()
			results[i] = br
			continue
		}
		q, err := parser.Parse(tokens)
		if err != nil {
			br.Error = "parse: " + err.Error()
			results[i] = br
			continue
		}
		res, err := eval.Eval(q, req.Doc)
		if err != nil {
			br.Error = "eval: " + err.Error()
			results[i] = br
			continue
		}
		br.Count = len(res)
		br.Results = res
		results[i] = br
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"results": results})
}

type parseResponse struct {
	Valid    bool   `json:"valid"`
	Segments int    `json:"segments"`
	Error    string `json:"error,omitempty"`
}

func handleParse(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if req.Path == "" {
		httpError(w, http.StatusBadRequest, "path is empty")
		return
	}
	tokens, err := lexer.Tokenize(req.Path)
	if err != nil {
		writeJSON(w, http.StatusOK, parseResponse{Valid: false, Error: err.Error()})
		return
	}
	q, err := parser.Parse(tokens)
	if err != nil {
		writeJSON(w, http.StatusOK, parseResponse{Valid: false, Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, parseResponse{Valid: true, Segments: len(q.Segs)})
}

func httpError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}

func ParsePort(addr string) int {
	parts := strings.Split(addr, ":")
	if len(parts) < 2 {
		return 0
	}
	p, _ := strconv.Atoi(parts[len(parts)-1])
	return p
}

func FormatAddr(addr string) string {
	port := ParsePort(addr)
	if port == 0 {
		return addr
	}
	return fmt.Sprintf("http://0.0.0.0:%d", port)
}
