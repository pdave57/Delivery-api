package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"deliver-api/database"
	"deliver-api/handler"
	"deliver-api/middleware"
	"deliver-api/models"
	"deliver-api/repository"
	"deliver-api/service"
	"deliver-api/upload"
	"deliver-api/ws"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	db := database.Connect()
	db.AutoMigrate(
		&models.User{},
		&models.Rider{},
		&models.Order{},
		&models.OrderItem{},
		&models.UserImage{},
	)

	// ─── Dependency Injection ─────────────────────────────────────────────────
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	authHandler := handler.NewAuthHandler(userService)

	orderRepo := repository.NewOrderRepository(db)
	orderService := service.NewOrderService(orderRepo, db)
	orderHandler := handler.NewOrderHandler(orderService)

	adminRepo := repository.NewAdminRepository(db)
	adminService := service.NewAdminService(adminRepo)
	adminHandler := handler.NewAdminHandler(adminService)

	hub := ws.NewHub()
	wsHandler := ws.NewHandler(hub, orderRepo)

	// Cloudinary uploader — fails fast if env vars are missing
	cloudinaryClient, err := upload.New()
	if err != nil {
		log.Fatalf("❌ Cloudinary init failed: %v", err)
	}
	uploadHandler := handler.NewUploadHandler(cloudinaryClient, db)

	mux := http.NewServeMux()

	// ─── Public ───────────────────────────────────────────────────────────────
	mux.HandleFunc("/user/register", authHandler.Register)
	mux.HandleFunc("/user/login", authHandler.Login)

	// ─── Profile (any authenticated user) ────────────────────────────────────
	// GET   /me          — view own profile
	// PATCH /me          — update name / email / password
	// POST  /me/photo    — upload personal photo (multipart, field: "photo")
	
	mux.HandleFunc("/me", middleware.Auth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			adminHandler.GetProfile(w, r)
		case http.MethodPatch:
			adminHandler.UpdateProfile(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	mux.HandleFunc("/me/photo", middleware.Auth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			uploadHandler.GetMyPhoto(w, r)
		case http.MethodPost:
			uploadHandler.UploadPhoto(w, r)
		default:
			http.NotFound(w, r)
		}
	}))

	// ─── User profile (any authenticated user) ───────────────────────────────
	
	mux.HandleFunc("/user/profile", authHandler.GetProfilehandler)

	// ─── Rider ────────────────────────────────────────────────────────────────
	// POST /orders                     — place order (auto-assigns nearest idle rider)
	// GET  /orders/my                  — list my orders
	// GET  /orders/{id}                — view single order
	mux.HandleFunc("/orders/placeorder", middleware.Auth(orderHandler.PlaceOrder))
	mux.HandleFunc("/orders/my", middleware.Auth(orderHandler.MyOrders))
	mux.HandleFunc("/orders/", middleware.Auth(orderHandler.GetOrder))

	// ─── Rider ────────────────────────────────────────────────────────────────
	// POST  /rider/register             — create rider profile
	// POST  /rider/photo        — upload vehicle photo (multipart, field: "photo")
	// GET   /rider/orders               — view assigned orders
	// PATCH /rider/orders/{id}/dispatch — start delivery
	// PATCH /rider/orders/{id}/deliver  — complete delivery → back to idle
	mux.HandleFunc("/rider/register", middleware.Auth(orderHandler.RegisterRider))
	mux.HandleFunc("/rider/orders", middleware.Auth(orderHandler.RiderOrders))
	mux.HandleFunc("/rider/orders/", middleware.Auth(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		switch {
		case strings.HasSuffix(path, "/dispatch"):
			orderHandler.StartDispatch(w, r)
		case strings.HasSuffix(path, "/deliver"):
			orderHandler.CompleteDelivery(w, r)
		default:
			http.NotFound(w, r)
		}
	}))

	// ─── User image by ID (any authenticated user) ────────────────────────────
	// GET /users/{id}/photo
	mux.HandleFunc("/users/", middleware.Auth(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/photo") {
			uploadHandler.GetPhotoByUserID(w, r)
		} else {
			http.NotFound(w, r)
		}
	}))

	// ─── Admin ────────────────────────────────────────────────────────────────
	// GET    /admin/orders?page=&limit=&status=
	// PATCH  /admin/orders/{id}/cancel
	// GET    /admin/users?page=&limit=&role=
	// GET    /admin/users/{id}
	// DELETE /admin/users/{id}
	// GET    /admin/riders?page=&limit=&status=
	// GET    /admin/riders/{id}
	// DELETE /admin/riders/{id}
	adminOnly := func(h http.HandlerFunc) http.HandlerFunc {
		return middleware.RequireRole(models.RoleAdmin, h)
	}
	mux.HandleFunc("/admin/orders", adminOnly(adminHandler.ListOrders))
	mux.HandleFunc("/admin/orders/", adminOnly(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/cancel") {
			adminHandler.CancelOrder(w, r)
		} else {
			http.NotFound(w, r)
		}
	}))
	mux.HandleFunc("/admin/users", adminOnly(adminHandler.ListUsers))
	mux.HandleFunc("/admin/users/", adminOnly(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/photo") {
			uploadHandler.GetPhotoByUserIDAdmin(w, r)
		} else {
			adminHandler.UserByID(w, r)
		}
	}))
	mux.HandleFunc("/admin/riders", adminOnly(adminHandler.ListRiders))
	mux.HandleFunc("/admin/riders/", adminOnly(adminHandler.RiderByID))

	// ─── WebSocket ────────────────────────────────────────────────────────────
	// WS /ws/rider?token=<jwt>              — rider streams GPS location
	// WS /ws/track/{order_id}?token=<jwt>  — client receives live rider location
	mux.HandleFunc("/ws/rider", middleware.AuthRider(orderRepo, wsHandler.RiderLocation))
	mux.HandleFunc("/ws/track/", middleware.Auth(wsHandler.TrackOrder))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	log.Println("🚀 Server running on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, middleware.CORS(mux)))
}