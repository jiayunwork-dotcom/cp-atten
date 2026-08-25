package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	cpio "cp-atten/internal/io"
	"cp-atten/internal/line"
	"cp-atten/internal/rule"
	"cp-atten/internal/runbook"
)

type Server struct {
	mux  *http.ServeMux
	addr string
	book *runbook.Book
}

func New(addr string) *Server {
	s := &Server{
		mux:  http.NewServeMux(),
		addr: addr,
		book: runbook.NewBook(64),
	}
	s.routes()
	return s
}

func Serve(addr string) error {
	return New(addr).ListenAndServe()
}

func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) Book() *runbook.Book {
	return s.book
}

func (s *Server) ListenAndServe() error {
	return http.ListenAndServe(s.addr, s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("/api/solve", s.handleSolve)
	s.mux.HandleFunc("/api/check", s.handleCheck)
	s.mux.HandleFunc("/api/history", s.handleHistory)
	s.mux.HandleFunc("/api/health", s.handleHealth)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "GET only")
		return
	}
	writeJSON(w, http.StatusOK, s.book.List())
}

func (s *Server) handleSolve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var doc cpio.Document
	if err := readJSON(r, &doc); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	filled, err := cpio.ApplyDefaults(&doc)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err := filled.Validate(); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	sol, err := filled.Solution()
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	sol = line.HoldSolveLive(sol)
	verdict, err := rule.Summarize(sol, filled.CriterionSpec())
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	profile := sol.Profile(filled.Samples)
	pts := make([]profilePoint, 0, len(profile))
	for _, p := range profile {
		pts = append(pts, profilePoint{
			X:         p.X,
			Delta:     p.Delta,
			Current:   p.Current,
			Potential: sol.PipePotentialAt(p.X, filled.NaturalPotential),
		})
	}
	imp := nullable(sol.Impedance)
	entry := runbook.Entry{
		ID:            fmt.Sprintf("run-%d", s.book.NextSeq()+1),
		Doc:           *filled,
		Alpha:         sol.Alpha,
		Impedance:     imp,
		ProtectLength: verdict.Protect.Length,
		Whole:         verdict.Protect.Whole,
		None:          verdict.Protect.None,
		Over:          verdict.Over.Flagged,
		Note:          filled.Name,
	}
	if err := s.book.Add(entry); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, solveResponse{
		Name:          filled.Name,
		Alpha:         sol.Alpha,
		Impedance:     imp,
		ProtectLength: verdict.Protect.Length,
		Whole:         verdict.Protect.Whole,
		None:          verdict.Protect.None,
		Over:          verdict.Over.Flagged,
		Coverage:      verdict.Protect.Coverage(filled.Length),
		Profile:       pts,
	})
}

func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var doc cpio.Document
	if err := readJSON(r, &doc); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	filled, err := cpio.ApplyDefaults(&doc)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	lp, err := filled.LineParams()
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	checks, err := rule.CrossRules(lp, filled.CriterionSpec())
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, checks)
}

func readJSON(r *http.Request, v interface{}) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return err
	}
	if len(body) == 0 {
		return fmt.Errorf("empty request body")
	}
	return json.Unmarshal(body, v)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

type profilePoint struct {
	X         float64 `json:"x"`
	Delta     float64 `json:"delta"`
	Current   float64 `json:"current"`
	Potential float64 `json:"potential"`
}

type solveResponse struct {
	Name          string         `json:"name"`
	Alpha         float64        `json:"alpha"`
	Impedance     *float64       `json:"impedance,omitempty"`
	ProtectLength float64        `json:"protect_length"`
	Whole         bool           `json:"whole"`
	None          bool           `json:"none"`
	Over          bool           `json:"over"`
	Coverage      float64        `json:"coverage"`
	Profile       []profilePoint `json:"profile"`
}

func nullable(v float64) *float64 {
	if v != v || v > 1e300 {
		return nil
	}
	return &v
}
