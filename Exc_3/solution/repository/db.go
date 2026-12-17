package repository

import (
	"ordersystem/model"
	"sync"
	"time"
)

type DatabaseHandler struct {
	// mu guards drinks and orders against concurrent requests
	mu sync.RWMutex
	// drinks represent all available drinks
	drinks []model.Drink
	// orders serves as order history
	orders []model.Order
}

func NewDatabaseHandler() *DatabaseHandler {
	// Init the drinks slice with some test data
	drinks := []model.Drink{
		{ID: 1, Name: "Water", Price: 2.5, Description: "Still water"},
		{ID: 2, Name: "Juice", Price: 3.5, Description: "Orange juice"},
		{ID: 3, Name: "Milk", Price: 2, Description: "Cows Milk"},
	}

	// Init orders slice with some test data
	orders := []model.Order{
		{DrinkID: 1, Amount: 2, CreatedAt: time.Now()},
		{DrinkID: 2, Amount: 1, CreatedAt: time.Now()},
	}

	return &DatabaseHandler{
		drinks: drinks,
		orders: orders,
	}
}

func (db *DatabaseHandler) GetDrinks() []model.Drink {
	db.mu.RLock()
	defer db.mu.RUnlock()
	return db.drinks
}

func (db *DatabaseHandler) GetOrders() []model.Order {
	db.mu.RLock()
	defer db.mu.RUnlock()
	return db.orders
}

// GetTotalledOrders calculates the total orders
// key = DrinkID, value = Amount of orders
func (db *DatabaseHandler) GetTotalledOrders() map[uint64]uint64 {
	db.mu.RLock()
	defer db.mu.RUnlock()
	totalledOrders := make(map[uint64]uint64)
	for _, order := range db.orders {
		totalledOrders[order.DrinkID] += order.Amount
	}
	return totalledOrders
}

// AddOrder adds an order to the orders slice
func (db *DatabaseHandler) AddOrder(order *model.Order) {
	if order.CreatedAt.IsZero() {
		order.CreatedAt = time.Now()
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	db.orders = append(db.orders, *order)
}
