package handler

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/Darllowin/subscription-service/internal/model"
	"github.com/Darllowin/subscription-service/internal/service"
)

type SubscriptionHandler struct {
	svc *service.SubscriptionService
	log *slog.Logger
}

func NewSubscriptionHandler(svc *service.SubscriptionService, log *slog.Logger) *SubscriptionHandler {
	return &SubscriptionHandler{svc: svc, log: log}
}

// CreateSubscription creates a new subscription

// Summary Создать новую подписку
// Tags Подписки
// Accept json
// Produce json
// Param body body model.CreateSubscriptionRequest true "Данные подписки"
// Success 201 {object} model.Subscription
// Failure 400 {object} map[string]string
// Failure 500 {object} map[string]string
// Router /api/v1/subscriptions [post]
func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := validateCreate(&req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	sub, err := h.svc.Create(r.Context(), &req)
	if err != nil {
		h.log.ErrorContext(r.Context(), "failed to create subscription", "error", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, sub)
}

// GetSubscription returns a subscription by ID

// Summary Получить подписку по ID
// Tags Подписки
// Produce json
// Param id path string true "UUID подписки"
// Success 200 {object} model.Subscription
// Failure 404 {object} map[string]string
// Failure 500 {object} map[string]string
// Router /api/v1/subscriptions/{id} [get]
func (h *SubscriptionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	sub, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			writeError(w, http.StatusNotFound, "subscription not found")
			return
		}
		h.log.ErrorContext(r.Context(), "failed to get subscription", "error", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, sub)
}

// ListSubscriptions returns a list of subscriptions

// Summary Получить список подписок
// Tags Подписки
// Produce json
// Param limit query int false "Количество записей (по умолчанию 20)"
// Param offset query int false "Смещение от начала (по умолчанию 0)"
// Param user_id query string false "Фильтр по ID пользователя"
// Param service_name query string false "Фильтр по названию сервиса"
// Success 200 {array} model.Subscription
// Failure 500 {object} map[string]string
// Router /api/v1/subscriptions [get]
func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	q := &model.ListSubscriptionsQuery{
		Limit:  getQueryInt(r, "limit", 20),
		Offset: getQueryInt(r, "offset", 0),
	}

	if uid := r.URL.Query().Get("user_id"); uid != "" {
		q.UserID = &uid
	}
	if sn := r.URL.Query().Get("service_name"); sn != "" {
		q.ServiceName = &sn
	}

	subs, err := h.svc.List(r.Context(), q)
	if err != nil {
		h.log.ErrorContext(r.Context(), "failed to list subscriptions", "error", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, subs)
}

// UpdateSubscription updates a subscription by ID

// Summary Обновить подписку
// Tags Подписки
// Accept json
// Produce json
// Param id path string true "UUID подписки"
// Param body body model.UpdateSubscriptionRequest true "Новые данные подписки"
// Success 200 {object} model.Subscription
// Failure 400 {object} map[string]string
// Failure 404 {object} map[string]string
// Failure 500 {object} map[string]string
// Router /api/v1/subscriptions/{id} [put]
func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req model.UpdateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.ServiceName == nil && req.Price == nil && req.StartDate == nil && req.EndDate == nil {
		writeError(w, http.StatusBadRequest, "no fields to update")
		return
	}

	sub, err := h.svc.Update(r.Context(), id, &req)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") || strings.Contains(err.Error(), "not found") {
			writeError(w, http.StatusNotFound, "subscription not found")
			return
		}
		h.log.ErrorContext(r.Context(), "failed to update subscription", "error", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, sub)
}

// DeleteSubscription deletes a subscription by ID

// Summary Удалить подписку
// Tags Подписки
// Produce json
// Param id path string true "UUID подписки"
// Success 204 "Подписка удалена"
// Failure 404 {object} map[string]string
// Failure 500 {object} map[string]string
// Router /api/v1/subscriptions/{id} [delete]
func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.svc.Delete(r.Context(), id); err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeError(w, http.StatusNotFound, "subscription not found")
			return
		}
		h.log.ErrorContext(r.Context(), "failed to delete subscription", "error", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// CalculateTotalCost calculates the total cost of subscriptions for a period

// Summary Рассчитать суммарную стоимость подписок за период
// Tags Подписки
// Produce json
// Param start_month query string true "Начало периода (MM-YYYY)"
// Param end_month query string true "Конец периода (MM-YYYY)"
// Param user_id query string false "Фильтр по ID пользователя"
// Param service_name query string false "Фильтр по названию сервиса"
// Success 200 {object} model.TotalCostResponse
// Failure 400 {object} map[string]string
// Failure 500 {object} map[string]string
// Router /api/v1/subscriptions/total-cost [get]
func (h *SubscriptionHandler) CalculateTotalCost(w http.ResponseWriter, r *http.Request) {
	q := &model.TotalCostQuery{
		StartMonth: r.URL.Query().Get("start_month"),
		EndMonth:   r.URL.Query().Get("end_month"),
	}

	if q.StartMonth == "" || q.EndMonth == "" {
		writeError(w, http.StatusBadRequest, "start_month and end_month are required")
		return
	}

	if uid := r.URL.Query().Get("user_id"); uid != "" {
		q.UserID = &uid
	}
	if sn := r.URL.Query().Get("service_name"); sn != "" {
		q.ServiceName = &sn
	}

	result, err := h.svc.CalculateTotalCost(r.Context(), q)
	if err != nil {
		h.log.ErrorContext(r.Context(), "failed to calculate total cost", "error", err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// Валидация обязательных полей при создании подписки.
func validateCreate(req *model.CreateSubscriptionRequest) error {
	if req.ServiceName == "" {
		return fmt.Errorf("missing or invalid required parameter: service_name")
	}
	if req.Price <= 0 {
		return fmt.Errorf("missing or invalid required parameter: price")
	}
	if req.UserID == "" {
		return fmt.Errorf("missing or invalid required parameter: user_id")
	}
	if req.StartDate == "" {
		return fmt.Errorf("missing or invalid required parameter: start_date")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func getQueryInt(r *http.Request, key string, defaultVal int) int {
	val := r.URL.Query().Get(key)
	if val == "" {
		return defaultVal
	}
	i, err := strconv.Atoi(val)
	if err != nil || i < 0 {
		return defaultVal
	}
	return i
}
