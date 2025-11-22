package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"linkchecker/internal/task"
)

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("/health", s.handleHealth)
	s.mux.HandleFunc("/links", s.handleLinks)
	s.mux.HandleFunc("/report", s.handleReport)
}



func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	resp := map[string]string{"status": "ok"}
	writeJSON(w, resp)
}


type linksRequest struct {
	Links []string `json:"links"`
}

type linksResponse struct {
	Links    map[string]string `json:"links"`
	LinksNum int64             `json:"links_num"`
}

func (s *Server) handleLinks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req linksRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.logger.Error("handleLinks: decode request failed",
			slog.String("error", err.Error()))
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if len(req.Links) == 0 {
		http.Error(w, "links is empty", http.StatusBadRequest)
		return
	}
	if len(req.Links) > 1000 {
		http.Error(w, "too many links", http.StatusBadRequest)
		return
	}

	cleaned := make([]string, 0, len(req.Links))
	for _, u := range req.Links {
		u = strings.TrimSpace(u)
		if u == "" {
			continue
		}
		cleaned = append(cleaned, u)
	}
	if len(cleaned) == 0 {
		http.Error(w, "all links are empty", http.StatusBadRequest)
		return
	}

	taskObj, doneCh, err := s.taskManager.Submit(cleaned)
	if err != nil {
		if errors.Is(err, task.ErrQueueFull) {
			s.logger.Error("handleLinks: queue full",
				slog.String("error", err.Error()))
			http.Error(w, "server overloaded, try later", http.StatusServiceUnavailable)
			return
		}
		s.logger.Error("handleLinks: submit task failed",
			slog.String("error", err.Error()))
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	<-doneCh

	taskObj, err = s.taskManager.GetTask(taskObj.ID)
	if err != nil {
		s.logger.Error("handleLinks: get task failed",
			slog.Int64("task_id", taskObj.ID),
			slog.String("error", err.Error()))
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	resp := linksResponse{
		Links:    make(map[string]string, len(taskObj.Links)),
		LinksNum: taskObj.ID,
	}
	for _, l := range taskObj.Links {
		resp.Links[l.URL] = string(l.Status)
	}

	writeJSON(w, resp)
}



type reportRequest struct {
	LinksList []int64 `json:"links_list"`
}

func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req reportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if len(req.LinksList) == 0 {
		http.Error(w, "links_list is empty", http.StatusBadRequest)
		return
	}
	if len(req.LinksList) > 1000 {
		http.Error(w, "too many task ids", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=\"report.pdf\"")

	if err := s.reporter.Generate(w, req.LinksList); err != nil {
		s.logger.Error("generate report failed",
			slog.String("error", err.Error()),
			slog.String("ids", idsToString(req.LinksList)),
		)
	
	}
}

func idsToString(ids []int64) string {
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, strconv.FormatInt(id, 10))
	}
	return strings.Join(parts, ",")
}


func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(true)
	_ = enc.Encode(v)
}
