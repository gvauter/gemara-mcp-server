package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type Server struct {
	Backend string
	Client  *http.Client
}

func NewServer(backend string) *Server {
	return &Server{
		Backend: backend,
		Client:  &http.Client{},
	}
}

type Tool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]any         `json:"parameters,omitempty"`
	Returns     map[string]any         `json:"returns,omitempty"`
}

type toolsEnvelope struct {
	Type  string `json:"type"`
	Tools []Tool `json:"tools"`
}

func (s *Server) toolList() []Tool {
	return []Tool{
		{
			Name:        "convert_to_gemara",
			Description: "Convert source text into Gemara artifact for a specific layer",
			Parameters: map[string]any{
				"layer":     map[string]any{"type": "integer", "required": true},
				"framework": map[string]any{"type": "string", "required": true},
				"text":      map[string]any{"type": "string", "required": true},
			},
		},
		{
			Name:        "author_gemara",
			Description: "Author Gemara artifact for a specific layer from instructions",
			Parameters: map[string]any{
				"layer":        map[string]any{"type": "integer", "required": true},
				"framework":    map[string]any{"type": "string", "required": true},
				"instructions": map[string]any{"type": "string", "required": true},
			},
		},
		{
			Name:        "validate_gemara",
			Description: "Validate a Gemara artifact for a specific layer",
			Parameters: map[string]any{
				"layer":    map[string]any{"type": "integer", "required": true},
				"artifact": map[string]any{"type": "object", "required": true},
			},
		},
		{
			Name:        "repair_gemara",
			Description: "Repair invalid Gemara YAML for a specific layer using error context",
			Parameters: map[string]any{
				"layer":     map[string]any{"type": "integer", "required": true},
				"framework": map[string]any{"type": "string"},
				"yaml":      map[string]any{"type": "string", "required": true},
				"error":     map[string]any{"type": "string", "required": true},
			},
		},
		{
			Name:        "merge_gemara",
			Description: "Merge multiple Gemara artifacts for a specific layer",
			Parameters: map[string]any{
				"layer":     map[string]any{"type": "integer", "required": true},
				"framework": map[string]any{"type": "string"},
				"artifacts": map[string]any{"type": "array", "required": true},
			},
		},
		{
			Name:        "convert_to_layer1",
			Description: "Convert source text into Gemara Layer 1",
			Parameters: map[string]any{
				"framework": map[string]any{"type": "string", "required": true},
				"text":      map[string]any{"type": "string", "required": true},
			},
		},
		{
			Name:        "author_layer1",
			Description: "Author Gemara Layer 1 from instructions",
			Parameters: map[string]any{
				"framework":    map[string]any{"type": "string", "required": true},
				"instructions": map[string]any{"type": "string", "required": true},
			},
		},
		{
			Name:        "repair_layer1",
			Description: "Repair invalid Layer 1 YAML using error context",
			Parameters: map[string]any{
				"framework": map[string]any{"type": "string"},
				"yaml":      map[string]any{"type": "string", "required": true},
				"error":     map[string]any{"type": "string", "required": true},
			},
		},
		{
			Name:        "validate_layer1",
			Description: "Validate Layer 1 document",
			Parameters: map[string]any{
				"layer1": map[string]any{"type": "object", "required": true},
			},
		},
		{
			Name:        "extract_text",
			Description: "Extract text from a local file path",
			Parameters: map[string]any{
				"path": map[string]any{"type": "string", "required": true},
			},
		},
		{
			Name:        "merge_layer1",
			Description: "Merge multiple Layer 1 docs",
			Parameters: map[string]any{
				"framework": map[string]any{"type": "string"},
				"docs":      map[string]any{"type": "array", "required": true},
			},
		},
	}
}

// HandleSSE serves a simple MCP-compatible SSE stream that announces available tools.
func (s *Server) HandleSSE(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	enc := json.NewEncoder(newLineWriter{w})
	env := toolsEnvelope{Type: "tools", Tools: s.toolList()}
	fmt.Fprintf(w, "event: tools\n")
	io.WriteString(w, "data: ")
	_ = enc.Encode(env)
	io.WriteString(w, "\n\n")
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

type newLineWriter struct{ w io.Writer }

func (n newLineWriter) Write(p []byte) (int, error) {
	return n.w.Write(p)
}

type messageRequest struct {
	ID   string         `json:"id"`
	Tool string         `json:"tool"`
	Args map[string]any `json:"args"`
}

type messageResponse struct {
	ID     string `json:"id"`
	OK     bool   `json:"ok"`
	Error  string `json:"error,omitempty"`
	Result any    `json:"result,omitempty"`
}

// HandleMessage receives tool invocations and proxies them to the HTTP backend.
func (s *Server) HandleMessage(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var req messageRequest
	if err := json.NewDecoder(bufio.NewReader(r.Body)).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(messageResponse{OK: false, Error: "bad request"})
		return
	}
	res := messageResponse{ID: req.ID}

	var backendURL string
	switch req.Tool {
	case "convert_to_gemara":
		backendURL = s.Backend + "/v1/convert_to_gemara"
	case "author_gemara":
		backendURL = s.Backend + "/v1/author_gemara"
	case "validate_gemara":
		backendURL = s.Backend + "/v1/validate_gemara"
	case "repair_gemara":
		backendURL = s.Backend + "/v1/repair_gemara"
	case "merge_gemara":
		backendURL = s.Backend + "/v1/merge_gemara"
	case "convert_to_layer1":
		backendURL = s.Backend + "/v1/convert_to_layer1"
	case "author_layer1":
		backendURL = s.Backend + "/v1/author_layer1"
	case "repair_layer1":
		backendURL = s.Backend + "/v1/repair_layer1"
	case "validate_layer1":
		backendURL = s.Backend + "/v1/validate_layer1"
	case "extract_text":
		backendURL = s.Backend + "/v1/extract_text"
	case "merge_layer1":
		backendURL = s.Backend + "/v1/merge_layer1"
	default:
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(messageResponse{ID: req.ID, OK: false, Error: "unknown tool"})
		return
	}

	payload, _ := json.Marshal(req.Args)
	httpReq, err := http.NewRequestWithContext(r.Context(), http.MethodPost, backendURL, bytesReader(payload))
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(messageResponse{ID: req.ID, OK: false, Error: err.Error()})
		return
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := s.Client.Do(httpReq)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(messageResponse{ID: req.ID, OK: false, Error: err.Error()})
		return
	}
	defer resp.Body.Close()

	var result any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("decode backend response error: %v", err)
	}
	res.OK = resp.StatusCode >= 200 && resp.StatusCode < 300
	if !res.OK {
		res.Error = fmt.Sprintf("backend status %s", resp.Status)
	}
	res.Result = result
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(res)
}

// bytesReader provides a lightweight io.Reader for a byte slice.
func bytesReader(b []byte) io.Reader { return &byteReader{b: b} }

type byteReader struct{ b []byte }

func (r *byteReader) Read(p []byte) (int, error) {
	if len(r.b) == 0 {
		return 0, io.EOF
	}
	n := copy(p, r.b)
	r.b = r.b[n:]
	return n, nil
}


