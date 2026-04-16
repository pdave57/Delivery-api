package handler

import (
	"deliver-api/middleware"
	"deliver-api/service"
	"deliver-api/utils"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

type OrderHandler struct {
	orderService service.OrderService
}

func NewOrderHandler(orderService service.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

func (h *OrderHandler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, _ := middleware.GetUserID(r)

	var input service.PlaceOrderInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	order, err := h.orderService.PlaceOrder(userID, input)
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: err.Error()})
		return
	}

	utils.JSON(w, http.StatusCreated, utils.ApiResponse{Success: true, Data: order})
}

func (h *OrderHandler) MyOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, _ := middleware.GetUserID(r)

	orders, err := h.orderService.GetMyOrders(userID)
	if err != nil {
		utils.JSON(w, http.StatusInternalServerError, utils.ApiResponse{Success: false, Message: "failed to fetch orders"})
		return
	}

	utils.JSON(w, http.StatusOK, utils.ApiResponse{Success: true, Data: orders})
}

func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	orderIDStr := strings.TrimPrefix(r.URL.Path, "/orders/")
	orderIDStr = strings.TrimSuffix(orderIDStr, "/")
	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: "invalid order id"})
		return
	}

	userID, ok := middleware.GetUserID(r)
	if !ok {
		utils.JSON(w, http.StatusUnauthorized, utils.ApiResponse{Success: false, Message: "unauthorized"})
		return
	}
	role, ok := middleware.GetRole(r)
	if !ok {
		utils.JSON(w, http.StatusUnauthorized, utils.ApiResponse{Success: false, Message: "unauthorized"})
		return
	}

	order, err := h.orderService.GetOrder(orderID, userID, role)
	if err != nil {
		utils.JSON(w, http.StatusNotFound, utils.ApiResponse{Success: false, Message: err.Error()})
		return
	}

	utils.JSON(w, http.StatusOK, utils.ApiResponse{Success: true, Data: order})
}

func (h *OrderHandler) RegisterRider(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, _ := middleware.GetUserID(r)

	rider, err := h.orderService.RegisterRider(userID)
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: err.Error()})
		return
	}

	utils.JSON(w, http.StatusCreated, utils.ApiResponse{Success: true, Data: rider})
}

func (h *OrderHandler) RiderOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, _ := middleware.GetUserID(r)

	orders, err := h.orderService.GetRiderOrders(userID)
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: err.Error()})
		return
	}

	utils.JSON(w, http.StatusOK, utils.ApiResponse{Success: true, Data: orders})
}

func (h *OrderHandler) StartDispatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, _ := middleware.GetUserID(r)

	orderIDStr := strings.TrimPrefix(r.URL.Path, "/rider/orders/")
	orderIDStr = strings.TrimSuffix(orderIDStr, "/dispatch")
	orderIDStr = strings.TrimSuffix(orderIDStr, "/")
	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: "invalid order id"})
		return
	}

	order, err := h.orderService.StartDispatch(userID, orderID)
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: err.Error()})
		return
	}

	utils.JSON(w, http.StatusOK, utils.ApiResponse{Success: true, Data: order})
}

func (h *OrderHandler) CompleteDelivery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, _ := middleware.GetUserID(r)

	orderIDStr := strings.TrimPrefix(r.URL.Path, "/rider/orders/")
	orderIDStr = strings.TrimSuffix(orderIDStr, "/deliver")
	orderIDStr = strings.TrimSuffix(orderIDStr, "/")
	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: "invalid order id"})
		return
	}

	order, err := h.orderService.CompleteDelivery(userID, orderID)
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: err.Error()})
		return
	}

	utils.JSON(w, http.StatusOK, utils.ApiResponse{Success: true, Data: order})
}
