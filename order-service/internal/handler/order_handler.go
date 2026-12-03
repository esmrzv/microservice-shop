package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	http2 "github.com/esmrzv/microservice-shop/order-service/internal/http"
	"github.com/esmrzv/microservice-shop/order-service/internal/middleware"
	"github.com/esmrzv/microservice-shop/order-service/internal/models"
	"github.com/esmrzv/microservice-shop/order-service/internal/service"
	"github.com/google/uuid"
)

const maxRequestBodySize = 1 << 20
const createOrderTimeout = time.Second * 15

type OrderHandler interface {
	Create(w http.ResponseWriter, r *http.Request)
	GetByID(w http.ResponseWriter, r *http.Request)
	GetByUserID(w http.ResponseWriter, r *http.Request)
}

type orderHandler struct {
	service service.OrderService
}

func NewOrderHandler(service service.OrderService) OrderHandler {
	return &orderHandler{
		service: service,
	}
}
func writeJSONDecodeError(w http.ResponseWriter, err error) {
	var maxBytesErr *http.MaxBytesError

	if errors.As(err, &maxBytesErr) {
		http.Error(
			w,
			"request body too large",
			http.StatusRequestEntityTooLarge,
		)
		return
	}

	http.Error(w, "invalid JSON body", http.StatusBadRequest)
}

func decodeJSONBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	decoder := json.NewDecoder(r.Body)

	if err := decoder.Decode(dst); err != nil {
		writeJSONDecodeError(w, err)
		return false
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			http.Error(w, "body must contain a single JSON value", http.StatusBadRequest)
		} else {
			writeJSONDecodeError(w, err)
		}
		return false
	}

	return true
}
func (h *orderHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(uuid.UUID)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req http2.CreateOrderRequest
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodySize)
	if !decodeJSONBody(w, r, &req) {
		return
	}
	items := make([]*models.OrderItem, 0, len(req.Items))
	for _, item := range req.Items {
		items = append(items, &models.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		})
	}
	ctx, cancel := context.WithTimeout(r.Context(), createOrderTimeout)
	defer cancel()
	order, err := h.service.Create(ctx, userID, items)
	if err != nil {
		http2.GetErrors(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(order)
}

func (h *orderHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	log.Println("GET /orders/{id} handler called")
	userID, ok := r.Context().Value(middleware.UserIDKey).(uuid.UUID)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	orderID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid order ID", http.StatusBadRequest)
		return
	}

	order, err := h.service.GetByID(r.Context(), userID, orderID)
	if err != nil {
		log.Printf("order handler error: %v", err)
		http2.GetErrors(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

func (h *orderHandler) GetByUserID(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(uuid.UUID)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	orders, err := h.service.GetByUserID(r.Context(), userID)
	if err != nil {
		http2.GetErrors(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orders)
}
