package handlers

import (
	"encoding/json"
	"net/http"
	"short-chain/services"
	"strconv"
)

type LogHandler struct {
	logs *services.AccessLogService
}

func NewLogHandler() *LogHandler {
	return &LogHandler{logs: services.NewAccessLogService()}
}

// GET /api/logs?short_link_id=123&page=1&page_size=20
func (h *LogHandler) List(w http.ResponseWriter, r *http.Request) {
	shortID, _ := strconv.Atoi(r.URL.Query().Get("short_link_id"))
	if shortID <= 0 {
		http.Error(w, "short_link_id 必填", http.StatusBadRequest)
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page <= 0 {
		page = 1
	}
	size, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if size <= 0 {
		size = 20
	}

	data, total, err := h.logs.GetList(shortID, page, size)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data":  data,
		"total": total,
		"page":  page,
		"size":  size,
	})
}

// GET /api/logs/stats?short_link_id=123
func (h *LogHandler) Stats(w http.ResponseWriter, r *http.Request) {
	shortID, _ := strconv.Atoi(r.URL.Query().Get("short_link_id"))
	if shortID <= 0 {
		http.Error(w, "short_link_id 必填", http.StatusBadRequest)
		return
	}
	stats, err := h.logs.GetStats(shortID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}
