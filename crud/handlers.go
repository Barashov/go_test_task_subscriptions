package crud

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"subscription-service/schemas"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) Register(r chi.Router) {
	r.Post("/", h.Create)
	r.Get("/", h.GetAll)
	r.Get("/{id}", h.GetByID)
	r.Put("/{id}", h.Update)
	r.Delete("/{id}", h.Delete)
	r.Get("/summary", h.Summary)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req schemas.CreateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	start, err := time.Parse("01-2006", req.StartDate)
	if err != nil {
		http.Error(w, "invalid start_date format (MM-YYYY)", http.StatusBadRequest)
		return
	}

	var end *time.Time
	if req.EndDate != nil {
		e, err := time.Parse("01-2006", *req.EndDate)
		if err != nil {
			http.Error(w, "invalid end_date format (MM-YYYY)", http.StatusBadRequest)
			return
		}
		end = &e
	}

	sub := &schemas.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   start,
		EndDate:     end,
	}

	created, err := h.repo.Create(r.Context(), sub)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	subs, err := h.repo.GetAll(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, subs)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	sub, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, sub)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req schemas.CreateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	start, err := time.Parse("01-2006", req.StartDate)
	if err != nil {
		http.Error(w, "invalid start_date format (MM-YYYY)", http.StatusBadRequest)
		return
	}

	var end *time.Time
	if req.EndDate != nil {
		e, err := time.Parse("01-2006", *req.EndDate)
		if err != nil {
			http.Error(w, "invalid end_date format (MM-YYYY)", http.StatusBadRequest)
			return
		}
		end = &e
	}

	sub := &schemas.Subscription{
		ID:          id,
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   start,
		EndDate:     end,
	}

	err = h.repo.Update(context.Background(), sub)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, sub)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.repo.Delete(r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Println("json encode error:", err)
	}
}

func monthsOverlap(subStart time.Time, subEnd *time.Time, from, to time.Time) int {
	start := maxTime(subStart, from)
	end := to
	if subEnd != nil && subEnd.Before(to) {
		end = *subEnd
	}
	if end.Before(start) {
		return 0
	}

	yearDiff := end.Year() - start.Year()
	monthDiff := int(end.Month()) - int(start.Month())
	return yearDiff*12 + monthDiff + 1
}

func maxTime(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func (h *Handler) Summary(w http.ResponseWriter, r *http.Request) {
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")
	if fromStr == "" || toStr == "" {
		http.Error(w, "query params 'from' and 'to' are required", http.StatusBadRequest)
		return
	}

	from, err := time.Parse("01-2006", fromStr)
	if err != nil {
		http.Error(w, "invalid 'from' format (MM-YYYY)", http.StatusBadRequest)
		return
	}
	to, err := time.Parse("01-2006", toStr)
	if err != nil {
		http.Error(w, "invalid 'to' format (MM-YYYY)", http.StatusBadRequest)
		return
	}

	if to.Before(from) {
		http.Error(w, "'to' must be >= 'from'", http.StatusBadRequest)
		return
	}

	var userID, serviceName *string
	if v := r.URL.Query().Get("user_id"); v != "" {
		userID = &v
	}
	if v := r.URL.Query().Get("service_name"); v != "" {
		serviceName = &v
	}

	subs, err := h.repo.FindForPeriod(r.Context(), from, to, userID, serviceName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	total := 0
	for _, s := range subs {
		months := monthsOverlap(s.StartDate, s.EndDate, from, to)
		total += months * s.Price
	}

	writeJSON(w, http.StatusOK, map[string]int{"total": total})
}
