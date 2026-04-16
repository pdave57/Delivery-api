package handler

import (
	"context"
	"deliver-api/middleware"
	"deliver-api/models"
	"deliver-api/upload"
	"deliver-api/utils"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UploadHandler struct {
	uploader *upload.Client
	db       *gorm.DB
}

func NewUploadHandler(uploader *upload.Client, db *gorm.DB) *UploadHandler {
	return &UploadHandler{uploader: uploader, db: db}
}

// POST /me/photo
// Accepts:  multipart/form-data, field name "photo"
// Auth:     client and rider only — admin is explicitly blocked
// Identity: user_id and role read exclusively from JWT context
//
// Flow:
//  1. Extract user_id + role from JWT context (set by Auth middleware)
//  2. Reject if role is not client or rider
//  3. Validate and compress via utils.ProcessUpload (magic-byte MIME check)
//  4. Upload photo (800px) + thumbnail (64px) to Cloudinary
//  5. Upsert UserImage row — one row per user, overwritten on re-upload

func (h *UploadHandler) UploadPhoto(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.JSON(w, http.StatusMethodNotAllowed, utils.ApiResponse{Success: false, Message: "method not allowed"})
		return
	}

	// user_id from JWT context only — injected by Auth middleware from token claims
	userID, ok := userIDFromCtx(r)
	if !ok {
		utils.JSON(w, http.StatusUnauthorized, utils.ApiResponse{Success: false, Message: "unauthorized"})
		return
	}

	// Only client and rider may upload identification photos — admin cannot
	role, ok := middleware.GetRole(r)
	if !ok || (role != models.RoleClient && role != models.RoleRider) {
		utils.JSON(w, http.StatusForbidden, utils.ApiResponse{Success: false, Message: "only client and rider accounts may upload identification photos"})
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: "request must be multipart/form-data"})
		return
	}

	file, fileHeader, err := r.FormFile("photo")
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: "field 'photo' is required"})
		return
	}
	defer file.Close()

	// Compress and resize — MIME validated from magic bytes inside ProcessUpload
	processed, err := utils.ProcessUpload(fileHeader)
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: err.Error()})
		return
	}

	ctx := context.Background()

	// Upload full-size photo
	photoPublicID := fmt.Sprintf("%s_photo", userID.String())
	photoResult, err := h.uploader.UploadBytes(ctx, processed.Photo.Data, upload.FolderPhotos, photoPublicID)
	if err != nil {
		utils.JSON(w, http.StatusInternalServerError, utils.ApiResponse{Success: false, Message: "photo upload failed: " + err.Error()})
		return
	}

	// Upload thumbnail
	thumbPublicID := fmt.Sprintf("%s_thumb", userID.String())
	thumbResult, err := h.uploader.UploadBytes(ctx, processed.Thumbnail.Data, upload.FolderThumbnails, thumbPublicID)
	if err != nil {
		utils.JSON(w, http.StatusInternalServerError, utils.ApiResponse{Success: false, Message: "thumbnail upload failed: " + err.Error()})
		return
	}

	// Upsert UserImage — one row per user, conflict on user_id updates in place
	image := models.UserImage{
		ID:                uuid.New(),
		UserID:            userID,
		PhotoURL:          photoResult.URL,
		ThumbnailURL:      thumbResult.URL,
		PhotoPublicID:     photoResult.PublicID,
		ThumbnailPublicID: thumbResult.PublicID,
	}

	if err := h.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"photo_url", "thumbnail_url",
			"photo_public_id", "thumbnail_public_id",
			"updated_at",
		}),
	}).Create(&image).Error; err != nil {
		utils.JSON(w, http.StatusInternalServerError, utils.ApiResponse{Success: false, Message: "failed to save image record"})
		return
	}

	utils.JSON(w, http.StatusOK, utils.ApiResponse{
		Success: true,
		Message: "photo uploaded successfully",
		Data: map[string]any{
			"photo_url":     photoResult.URL,
			"thumbnail_url": thumbResult.URL,
			"dimensions": map[string]any{
				"photo":     map[string]int{"width": processed.Photo.Width, "height": processed.Photo.Height},
				"thumbnail": map[string]int{"width": processed.Thumbnail.Width, "height": processed.Thumbnail.Height},
			},
		},
	})
}

// extractIDFromPath parses a UUID from a URL path after the given prefix.
// e.g. "/users/abc-123/photo" with prefix "/users/" → abc-123
func extractIDFromPath(r *http.Request, prefix string) (uuid.UUID, error) {
	path := strings.TrimPrefix(r.URL.Path, prefix)
	// strip any trailing segment like "/photo"
	if idx := strings.Index(path, "/"); idx != -1 {
		path = path[:idx]
	}
	return uuid.Parse(path)
}

// ─── GET /me/photo ────────────────────────────────────────────────────────────
// Returns the authenticated user's own photo and thumbnail URLs.
// user_id sourced from JWT context only.

func (h *UploadHandler) GetMyPhoto(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.JSON(w, http.StatusMethodNotAllowed, utils.ApiResponse{Success: false, Message: "method not allowed"})
		return
	}

	userID, ok := userIDFromCtx(r)
	if !ok {
		utils.JSON(w, http.StatusUnauthorized, utils.ApiResponse{Success: false, Message: "unauthorized"})
		return
	}

	img, err := h.findImageByUserID(userID)
	if err != nil {
		utils.JSON(w, http.StatusInternalServerError, utils.ApiResponse{Success: false, Message: err.Error()})
		return
	}
	if img == nil {
		utils.JSON(w, http.StatusNotFound, utils.ApiResponse{Success: false, Message: "no photo found for this user"})
		return
	}
	utils.JSON(w, http.StatusOK, utils.ApiResponse{Success: true, Message: "photo retrieved successfully", Data: img})
}

// ─── GET /users/{id}/photo ────────────────────────────────────────────────────
// Returns photo and thumbnail URLs for any user by their user ID in the URL path.
// Available to any authenticated user — user ID comes from path, never query param.

func (h *UploadHandler) GetPhotoByUserID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.JSON(w, http.StatusMethodNotAllowed, utils.ApiResponse{Success: false, Message: "method not allowed"})
		return
	}

	userID, err := extractIDFromPath(r, "/users/")
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: "invalid user id"})
		return
	}

	img, err := h.findImageByUserID(userID)
	if err != nil {
		utils.JSON(w, http.StatusInternalServerError, utils.ApiResponse{Success: false, Message: err.Error()})
		return
	}
	if img == nil {
		utils.JSON(w, http.StatusNotFound, utils.ApiResponse{Success: false, Message: "no photo found for this user"})
		return
	}
	utils.JSON(w, http.StatusOK, utils.ApiResponse{Success: true, Message: "photo retrieved successfully", Data: img})
}

// ─── GET /admin/users/{id}/photo ──────────────────────────────────────────────
// Admin variant of GetPhotoByUserID — same logic, different path prefix.

func (h *UploadHandler) GetPhotoByUserIDAdmin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.JSON(w, http.StatusMethodNotAllowed, utils.ApiResponse{Success: false, Message: "method not allowed"})
		return
	}

	userID, err := extractIDFromPath(r, "/admin/users/")
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{Success: false, Message: "invalid user id"})
		return
	}

	img, err := h.findImageByUserID(userID)
	if err != nil {
		utils.JSON(w, http.StatusInternalServerError, utils.ApiResponse{Success: false, Message: err.Error()})
		return
	}
	if img == nil {
		utils.JSON(w, http.StatusNotFound, utils.ApiResponse{Success: false, Message: "no photo found for this user"})
		return
	}
	utils.JSON(w, http.StatusOK, utils.ApiResponse{Success: true, Message: "photo retrieved successfully", Data: img})
}

// ─── shared DB lookup ─────────────────────────────────────────────────────────

func (h *UploadHandler) findImageByUserID(userID uuid.UUID) (*models.UserImage, error) {
	var img models.UserImage
	err := h.db.Where("user_id = ?", userID).First(&img).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &img, err
}