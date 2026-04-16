package handler

import (
	"deliver-api/service"
	"deliver-api/utils"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type AdminHandler struct {
	adminService service.AdminService
	validate     *validator.Validate
}

func NewAdminHandler(adminService service.AdminService) *AdminHandler {
	return &AdminHandler{
		adminService: adminService,
		validate:     validator.New(),
	}
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func userIDFromCtx(r *http.Request) (uuid.UUID, bool) {
	userIDStr := r.Context().Value("user_id")
	if userIDStr == nil {
		return uuid.Nil, false
	}
	
	userID, ok := userIDStr.(uuid.UUID)
	return userID, ok
}

func queryInt(r *http.Request, key string, def int) int {
	val := r.URL.Query().Get(key)
	if val == "" {
		return def
	}
	n, err := strconv.Atoi(val)
	if err != nil {
		return def
	}
	return n
}

func extractLastSegment(r *http.Request, prefix string) (uuid.UUID, error) {
	path := strings.TrimPrefix(r.URL.Path, prefix)
	path = strings.TrimSuffix(path, "/")
	// Handle sub-paths like /admin/orders/{id}/cancel — take the segment after prefix
	parts := strings.Split(path, "/")
	return uuid.Parse(parts[0])
}

// ─── Admin: Orders ────────────────────────────────────────────────────────────
// GET    /admin/orders?page=1&limit=20&status=pending
// PATCH  /admin/orders/{id}/cancel

func (h *AdminHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.JSON(w, http.StatusMethodNotAllowed, utils.ApiResponse{Success: false, Message: "method not allowed"})
		return
	}

	result, err := h.adminService.ListAllOrders(service.ListOrdersFilter{
		Page:   queryInt(r, "page", 1),
		Limit:  queryInt(r, "limit", 20),
		Status: r.URL.Query().Get("status"),
	})
	if err != nil {
		utils.JSON(w, http.StatusInternalServerError, utils.ApiResponse{Success: false, Message: err.Error()})
		return
	}
	utils.JSON(w, http.StatusOK, utils.ApiResponse{Success: true, Data: result})
}

func (h *AdminHandler) CancelOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		utils.JSON(w, http.StatusMethodNotAllowed, utils.ApiResponse{Success: false, Message: "method not allowed"})
		return
	}

	orderID, err := extractLastSegment(r, "/admin/orders/")
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: "invalid order id"})
		return
	}

	if err := h.adminService.CancelOrder(orderID); err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: err.Error()})
		return
	}
	utils.JSON(w, http.StatusOK, utils.ApiResponse{Success: true, Message: "order cancelled"})
}

// ─── Admin: Users ─────────────────────────────────────────────────────────────
// GET    /admin/users?page=1&limit=20&role=client
// GET    /admin/users/{id}
// DELETE /admin/users/{id}

func (h *AdminHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.JSON(w, http.StatusMethodNotAllowed, utils.ApiResponse{Success: false, Message: "method not allowed"})
		return
	}

	result, err := h.adminService.ListAllUsers(service.ListUsersFilter{
		Page:  queryInt(r, "page", 1),
		Limit: queryInt(r, "limit", 20),
		Role:  r.URL.Query().Get("role"),
	})
	if err != nil {
		utils.JSON(w, http.StatusInternalServerError, utils.ApiResponse{Success: false, Message: err.Error()})
		return
	}
	utils.JSON(w, http.StatusOK, utils.ApiResponse{Success: true, Data: result})
}

func (h *AdminHandler) UserByID(w http.ResponseWriter, r *http.Request) {
	userID, err := extractLastSegment(r, "/admin/users/")
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: "invalid user id"})
		return
	}

	switch r.Method {
	case http.MethodGet:
		user, err := h.adminService.GetUser(userID)
		if err != nil {
			utils.JSON(w, http.StatusNotFound, utils.ApiResponse{Success: false, Message: err.Error()})
			return
		}
		utils.JSON(w, http.StatusOK, utils.ApiResponse{Success: true, Data: user})

	case http.MethodDelete:
		if err := h.adminService.DeleteUser(userID); err != nil {
			utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: err.Error()})
			return
		}
		utils.JSON(w, http.StatusOK, utils.ApiResponse{Success: true, Message: "user deleted"})

	default:
		utils.JSON(w, http.StatusMethodNotAllowed, utils.ApiResponse{Success: false, Message: "method not allowed"})
	}
}

// ─── Admin: Riders ────────────────────────────────────────────────────────────
// GET    /admin/riders?page=1&limit=20&status=idle
// GET    /admin/riders/{id}
// DELETE /admin/riders/{id}

func (h *AdminHandler) ListRiders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.JSON(w, http.StatusMethodNotAllowed, utils.ApiResponse{Success: false, Message: "method not allowed"})
		return
	}

	result, err := h.adminService.ListAllRiders(service.ListRidersFilter{
		Page:   queryInt(r, "page", 1),
		Limit:  queryInt(r, "limit", 20),
		Status: r.URL.Query().Get("status"),
	})
	if err != nil {
		utils.JSON(w, http.StatusInternalServerError, utils.ApiResponse{Success: false, Message: err.Error()})
		return
	}
	utils.JSON(w, http.StatusOK, utils.ApiResponse{Success: true, Data: result})
}

func (h *AdminHandler) RiderByID(w http.ResponseWriter, r *http.Request) {
	riderID, err := extractLastSegment(r, "/admin/riders/")
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: "invalid rider id"})
		return
	}

	switch r.Method {
	case http.MethodGet:
		rider, err := h.adminService.GetRider(riderID)
		if err != nil {
			utils.JSON(w, http.StatusNotFound, utils.ApiResponse{Success: false, Message: err.Error()})
			return
		}
		utils.JSON(w, http.StatusOK, utils.ApiResponse{Success: true, Data: rider})

	case http.MethodDelete:
		if err := h.adminService.DeleteRider(riderID); err != nil {
			utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: err.Error()})
			return
		}
		utils.JSON(w, http.StatusOK, utils.ApiResponse{Success: true, Message: "rider deleted"})

	default:
		utils.JSON(w, http.StatusMethodNotAllowed, utils.ApiResponse{Success: false, Message: "method not allowed"})
	}
}

// ─── User: Update Profile ─────────────────────────────────────────────────────
// PATCH /me

func (h *AdminHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		utils.JSON(w, http.StatusMethodNotAllowed, utils.ApiResponse{Success: false, Message: "method not allowed"})
		return
	}

	userID, ok := userIDFromCtx(r)
	if !ok {
		utils.JSON(w, http.StatusUnauthorized, utils.ApiResponse{Success: false, Message: "unauthorized"})
		return
	}

	var input service.UpdateProfileInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: "invalid request body"})
		return
	}

	if err := h.validate.Struct(input); err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: err.Error()})
		return
	}

	user, err := h.adminService.UpdateProfile(userID, input)
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: err.Error()})
		return
	}
	utils.JSON(w, http.StatusOK, utils.ApiResponse{Success: true, Data: user})
}

// ─── User: Get Own Profile ────────────────────────────────────────────────────
// GET /me

func (h *AdminHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.JSON(w, http.StatusMethodNotAllowed, utils.ApiResponse{Success: false, Message: "method not allowed"})
		return
	}

	userID, ok := userIDFromCtx(r)
	if !ok {
		utils.JSON(w, http.StatusUnauthorized, utils.ApiResponse{Success: false, Message: "unauthorized"})
		return
	}

	user, err := h.adminService.GetUser(userID)
	if err != nil {
		utils.JSON(w, http.StatusNotFound, utils.ApiResponse{Success: false, Message: err.Error()})
		return
	}
	utils.JSON(w, http.StatusOK, utils.ApiResponse{Success: true, Data: user})
}