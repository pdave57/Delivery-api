package middleware

import (
	"context"
	"deliver-api/models"
	"deliver-api/repository"
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type contextKey string

const (
	ContextUserID  contextKey = "user_id"
	ContextRole    contextKey = "role"
	ContextRiderID contextKey = "rider_id"
)

func writeErr(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func parseToken(r *http.Request) (jwt.MapClaims, error) {
	tokenStr := ""
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		tokenStr = strings.TrimPrefix(auth, "Bearer ")
	} else {
		// WS connections send token as query param since they can't set headers
		tokenStr = r.URL.Query().Get("token")
	}
	if tokenStr == "" {
		return nil, jwt.ErrTokenMalformed
	}

	secret := os.Getenv("JWT_SECRET")
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
}

// Auth validates JWT (Authorization header or ?token= for WebSocket)
func Auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, err := parseToken(r)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}
		userIDStr, _ := claims["user_id"].(string)
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "invalid user id in token")
			return
		}
		roleStr, _ := claims["role"].(string)
		ctx := context.WithValue(r.Context(), ContextUserID, userID)
		ctx = context.WithValue(ctx, ContextRole, models.Role(roleStr))
		next(w, r.WithContext(ctx))
	}
}

// AuthRider validates JWT, enforces rider role, resolves rider_id into context
func AuthRider(orderRepo repository.OrderRepository, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, err := parseToken(r)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}
		userIDStr, _ := claims["user_id"].(string)
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "invalid user id in token")
			return
		}
		roleStr, _ := claims["role"].(string)
		if models.Role(roleStr) != models.RoleRider {
			writeErr(w, http.StatusForbidden, "rider role required")
			return
		}
		rider, err := orderRepo.FindRiderByUserID(userID)
		if err != nil || rider == nil {
			writeErr(w, http.StatusForbidden, "rider profile not found — call POST /rider/register first")
			return
		}
		ctx := context.WithValue(r.Context(), ContextUserID, userID)
		ctx = context.WithValue(ctx, ContextRole, models.RoleRider)
		ctx = context.WithValue(ctx, ContextRiderID, rider.ID)
		next(w, r.WithContext(ctx))
	}
}

// RequireRole wraps Auth and enforces a role
func RequireRole(role models.Role, next http.HandlerFunc) http.HandlerFunc {
	return Auth(func(w http.ResponseWriter, r *http.Request) {
		ctxRole, _ := r.Context().Value(ContextRole).(models.Role)
		if ctxRole != role {
			writeErr(w, http.StatusForbidden, "insufficient permissions")
			return
		}
		next(w, r)
	})
}

// GetUserID extracts user_id from request context
func GetUserID(r *http.Request) (uuid.UUID, bool) {
	val := r.Context().Value(ContextUserID)
	if val == nil {
		return uuid.Nil, false
	}
	id, ok := val.(uuid.UUID)
	return id, ok
}

// GetRole extracts role from request context
func GetRole(r *http.Request) (models.Role, bool) {
	val := r.Context().Value(ContextRole)
	if val == nil {
		return "", false
	}
	role, ok := val.(models.Role)
	return role, ok
}