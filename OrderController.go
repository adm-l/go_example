package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

type order struct {
	ID       string  `json:"id" binding:"required"`
	UserID   string  `json:"user_id" binding:"required"`
	Amount   float64 `json:"amount" binding:"required"`
	Currency string  `json:"currency" binding:"required"`
	Status   string  `json:"status" binding:"required"`
}

var orderData = []order{
	{ID: "1", UserID: "1", Amount: 100.0, Currency: "USD", Status: "pending"},
	{ID: "2", UserID: "2", Amount: 200.0, Currency: "USD", Status: "completed"},
	{ID: "3", UserID: "1", Amount: 150.0, Currency: "USD", Status: "pending"},
}

func GetOrder(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.Error(&AppError{
			Message: "id is required",
			Code:    400,
		})
	}
	for _, o := range orderData {
		if o.ID == id {
			SuccessResponse(c, "Order retrieved successfully", o)
			return
		}
	}
	c.Error(&AppError{
		Message: "Order not found",
		Code:    404,
	})
}

func AllOrders(c *gin.Context) {

	SuccessResponse(c, "Orders retrieved successfully", orderData)

}
func AddOrder(c *gin.Context) {
	var newOrder order

	if err := c.BindJSON(&newOrder); err != nil {
		fmt.Println(err)
		return
	}

	orderData = append(orderData, newOrder)
	SuccessResponse(c, "Order added successfully", newOrder)
}

func UpdateOrder(c *gin.Context) {
	id := c.Param("id")
	var updatedOrder order
	err := c.BindJSON(&updatedOrder)
	if err != nil {
		c.JSON(400, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}
	for i, o := range orderData {
		if o.ID == id {
			orderData[i] = updatedOrder
			break
		}
	}
	SuccessResponse(c, "Order updated successfully", nil)
}

func DeleteOrder(c *gin.Context) {
	id := c.Param("id")
	for i, o := range orderData {
		if o.ID == id {
			orderData = append(orderData[:i], orderData[i+1:]...)
			break
		}
	}
	SuccessResponse(c, "Order deleted successfully", nil)
}

func UploadFile(c *gin.Context) {
	file, err := c.FormFile("test")
	if err != nil {
		c.JSON(400, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}
	c.SaveUploadedFile(file, file.Filename)
	SuccessResponse(c, "File uploaded successfully", nil)
}
