package handler

import (
	"bytes"
	"deliver-api/dtos"
	"deliver-api/middleware"
	"deliver-api/service"
	"deliver-api/utils"
	"encoding/json"
	"io"
	"log"
	"net/http"
)

type AuthHandler struct {
	Service service.UserServiceInterface
}

func NewAuthHandler(s service.UserServiceInterface) *AuthHandler {
	return &AuthHandler{Service: s}
}

// Register handles user registration
// POST /user/register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	log.Printf("[DEBUG] Register - Method: %s, Content-Type: %q, Content-Length: %d", r.Method, r.Header.Get("Content-Type"), r.ContentLength)

	if r.Method != http.MethodPost {
		utils.JSON(w, http.StatusMethodNotAllowed, utils.ApiResponse{
			Success: false,
			Message: "Method not allowed",
		})
		return
	}

	// Read raw body
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("[DEBUG] Register - Failed to read body: %v", err)
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{
			Success: false,
			Message: "Failed to read request body",
		})
		return
	}
	defer r.Body.Close()

	log.Printf("[DEBUG] Register - Raw body (%d bytes): %s", len(bodyBytes), string(bodyBytes))

	// Trim whitespace/newlines that some clients add
	bodyBytes = bytes.TrimSpace(bodyBytes)

	if len(bodyBytes) == 0 {
		log.Printf("[DEBUG] Register - Empty body")
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{
			Success: false,
			Message: "Request body is empty",
		})
		return
	}

	var input dtos.RegisterDto
	if err := json.Unmarshal(bodyBytes, &input); err != nil {
		log.Printf("[DEBUG] Register - JSON parse error: %v", err)
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{
			Success: false,
			Message: "Invalid JSON: " + err.Error(),
		})
		return
	}

	log.Printf("[DEBUG] Register - Parsed successfully: name=%q email=%q phone=%q role=%q", input.Name, input.Email, input.Phone, input.Role)

	user, err := h.Service.Register(input)
	if err != nil {
		log.Printf("[DEBUG] Register - Service error: %v", err)
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	log.Printf("[DEBUG] Register - Success: user created with ID %s", user.ID)
	utils.JSON(w, http.StatusCreated, utils.ApiResponse{
		Success: true,
		Message: "User registered successfully",
		Data:    user.ToSafeResponse(),
	})
}

// Login handles user authentication
// POST /user/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.JSON(w, http.StatusMethodNotAllowed, utils.ApiResponse{
			Success: false,
			Message: "Method not allowed",
		})
		return
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{
			Success: false,
			Message: "Failed to read request body",
		})
		return
	}
	defer r.Body.Close()

	if len(bodyBytes) == 0 {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{
			Success: false,
			Message: "Request body is empty",
		})
		return
	}

	bodyBytes = bytes.TrimSpace(bodyBytes)

	var input dtos.LoginDto
	if err := json.Unmarshal(bodyBytes, &input); err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{
			Success: false,
			Message: "Invalid JSON: " + err.Error(),
		})
		return
	}

	token, user, err := h.Service.Login(input)
	if err != nil {
		utils.JSON(w, http.StatusUnauthorized, utils.ApiResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	utils.JSON(w, http.StatusOK, utils.ApiResponse{
		Success: true,
		Message: "Login successful",
		Data: map[string]interface{}{
			"token": token,
			"user":  user.ToSafeResponse(),
		},
	})

	
}

// GetProfilehandler handles fetching user profile
// GET /user/profile
func (h *AuthHandler) GetProfilehandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		utils.JSON(w, http.StatusUnauthorized, utils.ApiResponse{
			Success: false,
			Message: "unauthorized",
		})
		return
	}

	user, err := h.Service.GetUserByID(userID)
	if err != nil {
		utils.JSON(w, http.StatusUnauthorized, utils.ApiResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	utils.JSON(w, http.StatusOK, utils.ApiResponse{
		Success: true,
		Message: "Profile fetched successfully",
		Data:    user.ToSafeResponse(),
	})
}