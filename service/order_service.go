package service

import (
	"deliver-api/models"
	"deliver-api/repository"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PlaceOrderInput struct {
	PickupAddress  string          `json:"pickup_address" validate:"required"`
	PickupLat      float64         `json:"pickup_lat"`
	PickupLng      float64         `json:"pickup_lng"`
	DropoffAddress string          `json:"dropoff_address" validate:"required"`
	DropoffLat     float64         `json:"dropoff_lat"`
	DropoffLng     float64         `json:"dropoff_lng"`
	Note           string          `json:"note"`
	Items          []OrderItemInput `json:"items" validate:"required,min=1,dive"`
}

type OrderItemInput struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
	Quantity    int    `json:"quantity" validate:"required,min=1"`
}

type OrderService interface {
	PlaceOrder(clientID uuid.UUID, input PlaceOrderInput) (*models.Order, error)
	GetOrder(orderID uuid.UUID, requesterID uuid.UUID, role models.Role) (*models.Order, error)
	GetMyOrders(clientID uuid.UUID) ([]models.Order, error)
	GetRiderOrders(userID uuid.UUID) ([]models.Order, error)
	StartDispatch(userID uuid.UUID, orderID uuid.UUID) (*models.Order, error)
	CompleteDelivery(userID uuid.UUID, orderID uuid.UUID) (*models.Order, error)
	RegisterRider(userID uuid.UUID) (*models.Rider, error)
}

type orderService struct {
	repo repository.OrderRepository
	db   *gorm.DB
}

func NewOrderService(repo repository.OrderRepository, db *gorm.DB) OrderService {
	return &orderService{repo: repo, db: db}
}

func (s *orderService) PlaceOrder(clientID uuid.UUID, input PlaceOrderInput) (*models.Order, error) {
	order := &models.Order{
		ClientID:       clientID,
		PickupAddress:  input.PickupAddress,
		DropoffAddress: input.DropoffAddress,
		Note:           input.Note,
		Status:         models.OrderStatusPending,
	}

	// Attach coordinates if provided
	if input.PickupLat != 0 || input.PickupLng != 0 {
		order.PickupLat = &input.PickupLat
		order.PickupLng = &input.PickupLng
	}
	if input.DropoffLat != 0 || input.DropoffLng != 0 {
		order.DropoffLat = &input.DropoffLat
		order.DropoffLng = &input.DropoffLng
	}

	for _, item := range input.Items {
		order.Items = append(order.Items, models.OrderItem{
			Name:        item.Name,
			Description: item.Description,
			Quantity:    item.Quantity,
		})
	}

	err := s.db.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.NewOrderRepository(tx)

		if err := txRepo.Create(order); err != nil {
			return err
		}

		// Find nearest idle rider if pickup coordinates available, else any idle rider
		var rider *models.Rider
		var err error
		if input.PickupLat != 0 && input.PickupLng != 0 {
			rider, err = txRepo.FindNearestIdleRider(input.PickupLat, input.PickupLng)
		} else {
			rider, err = txRepo.FindIdleRider()
		}
		if err != nil {
			return err
		}

		if rider != nil {
			if err := txRepo.AssignToRider(order.ID, rider.ID); err != nil {
				return err
			}
			if err := txRepo.SetRiderStatus(rider.ID, models.RiderStatusDispatching); err != nil {
				return err
			}
			order.RiderID = &rider.ID
			order.Status = models.OrderStatusAssigned
			now := time.Now()
			order.AssignedAt = &now
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.repo.FindByID(order.ID)
}

func (s *orderService) GetOrder(orderID uuid.UUID, requesterID uuid.UUID, role models.Role) (*models.Order, error) {
	order, err := s.repo.FindByID(orderID)
	if err != nil || order == nil {
		return nil, errors.New("order not found")
	}
	if role == models.RoleClient && order.ClientID != requesterID {
		return nil, errors.New("unauthorized")
	}
	if role == models.RoleRider {
		rider, err := s.repo.FindRiderByUserID(requesterID)
		if err != nil || rider == nil || order.RiderID == nil || *order.RiderID != rider.ID {
			return nil, errors.New("unauthorized")
		}
	}
	return order, nil
}

func (s *orderService) GetMyOrders(clientID uuid.UUID) ([]models.Order, error) {
	return s.repo.FindByClientID(clientID)
}

func (s *orderService) GetRiderOrders(userID uuid.UUID) ([]models.Order, error) {
	rider, err := s.repo.FindRiderByUserID(userID)
	if err != nil || rider == nil {
		return nil, errors.New("rider profile not found")
	}
	return s.repo.FindByRiderID(rider.ID)
}

func (s *orderService) StartDispatch(userID uuid.UUID, orderID uuid.UUID) (*models.Order, error) {
	rider, err := s.repo.FindRiderByUserID(userID)
	if err != nil || rider == nil {
		return nil, errors.New("rider profile not found")
	}
	order, err := s.repo.FindByID(orderID)
	if err != nil || order == nil {
		return nil, errors.New("order not found")
	}
	if order.RiderID == nil || *order.RiderID != rider.ID {
		return nil, errors.New("this order is not assigned to you")
	}
	if order.Status != models.OrderStatusAssigned {
		return nil, errors.New("order is not in assigned state")
	}
	now := time.Now()
	if err := s.repo.UpdateStatus(orderID, models.OrderStatusDispatching, &now); err != nil {
		return nil, err
	}
	return s.repo.FindByID(orderID)
}

func (s *orderService) CompleteDelivery(userID uuid.UUID, orderID uuid.UUID) (*models.Order, error) {
	rider, err := s.repo.FindRiderByUserID(userID)
	if err != nil || rider == nil {
		return nil, errors.New("rider profile not found")
	}
	order, err := s.repo.FindByID(orderID)
	if err != nil || order == nil {
		return nil, errors.New("order not found")
	}
	if order.RiderID == nil || *order.RiderID != rider.ID {
		return nil, errors.New("this order is not assigned to you")
	}
	if order.Status != models.OrderStatusDispatching {
		return nil, errors.New("order is not in dispatching state")
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.NewOrderRepository(tx)
		now := time.Now()
		if err := txRepo.UpdateStatus(orderID, models.OrderStatusDelivered, &now); err != nil {
			return err
		}
		return txRepo.SetRiderStatus(rider.ID, models.RiderStatusIdle)
	})
	if err != nil {
		return nil, err
	}

	return s.repo.FindByID(orderID)
}

func (s *orderService) RegisterRider(userID uuid.UUID) (*models.Rider, error) {
	existing, err := s.repo.FindRiderByUserID(userID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil
	}
	rider := &models.Rider{
		UserID: userID,
		Status: models.RiderStatusIdle,
	}
	if err := s.repo.CreateRider(rider); err != nil {
		return nil, err
	}
	return rider, nil
}