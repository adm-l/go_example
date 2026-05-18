package main

import "fmt"

type OrderService struct{}

func (o OrderService) GetOrderService(id string) (*order, error) {
	for _, o := range orderData {
		if o.ID == id {
			return &o, nil
		}
	}
	return nil, fmt.Errorf("order not found")
}
func (o OrderService) AddOrderService(newOrder order) error {
	orderData = append(orderData, newOrder)
	return nil
}
