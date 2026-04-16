package dtos

type CreateOrderDto struct {
	PickupLocation	string	`json:"pickup_location"`
	DropoffLocation	string	`json:"dropoff_location"`
	Items []OrderItemDto	`json:"items"` 

}

type OrderItemDto struct {
	Name			string		`json:"name"`
	Description		string		`json:"description"`
	Quantity		int		    
}