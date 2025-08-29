package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"jsnclient/internal/check"
	"jsnclient/internal/config"

	"github.com/go-chi/chi/v5"
)

// Server holds the dependencies for the HTTP server, including configuration and the router.
type Server struct {
	config *config.Config
	router http.Handler
}

// NewServer creates and configures a new server instance, setting up the API routes.
func NewServer(cfg *config.Config) *Server {
	r := chi.NewRouter()

	s := &Server{
		config: cfg,
		router: r,
	}

	// Register the handler for the query endpoint.
	r.Get("/api/v1/query/{command}", s.handleQuery)

	return s
}

// Start runs the HTTP or HTTPS server based on the configuration.
func (s *Server) Start() error {
	addr := fmt.Sprintf("0.0.0.0:%d", s.config.WebServer.Port)
	fmt.Printf("JSNClient starting on %s\n", addr)

	if s.config.WebServer.UseSSL {
		fmt.Println("SSL is enabled.")
		return http.ListenAndServeTLS(addr, s.config.WebServer.Certificate, s.config.WebServer.CertificateKey, s.router)
	}
	return http.ListenAndServe(addr, s.router)
}

// handleQuery is the HTTP handler for the /api/v1/query/{command} endpoint.
// It executes a configured script and returns the result in a JSON format
// compatible with NSClient++.
func (s *Server) handleQuery(w http.ResponseWriter, r *http.Request) {
	commandName := chi.URLParam(r, "command")

	script, ok := s.config.Scripts[commandName]
	if !ok {
		http.Error(w, fmt.Sprintf("command '%s' not found in configuration", commandName), http.StatusNotFound)
		return
	}

	// Substitute arguments from the query string (e.g., ?arg=val1&arg=val2)
	// into the script command (e.g., check_args.sh $ARG1$ $ARG2$).
	args := r.URL.Query()["arg"]
	for i, arg := range args {
		placeholder := fmt.Sprintf("$ARG%d$", i+1)
		script = strings.Replace(script, placeholder, arg, -1)
	}

	// Use a default timeout for now. This could be made configurable per-script later.
	timeout := 10 * time.Second
	result, err := check.RunCommand(script, timeout)
	if err != nil {
		// This indicates an error in setting up or executing the command,
		// not the script's own Nagios-compliant result.
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// This response structure mimics the NSClient++ REST API for compatibility.
	type Line struct {
		Message  string `json:"message"`
		PerfData string `json:"perf_data,omitempty"`
	}
	type ResponsePayload struct {
		Command string `json:"command"`
		Result  int    `json:"result"`
		Lines   []Line `json:"lines"`
	}

	response := ResponsePayload{
		Command: commandName,
		Result:  int(result.Status),
		Lines: []Line{
			{
				Message:  result.Message,
				PerfData: result.PerfData,
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode([]ResponsePayload{response}); err != nil {
		// Log the encoding error if you have a logger
		fmt.Printf("Error encoding response: %v\n", err)
	}
}
