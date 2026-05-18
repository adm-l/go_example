package main

import (
	"github.com/gin-gonic/gin"
)

type user struct {
	Name string `json:"name"`
	ID   string `json:"id"`
}
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

var data []user

func main() {
	ConnectDB()
	r := gin.Default()
	r.Use(RecoveryMiddleware())
	r.Use(ErrorMiddleware())
	UserRoutes(r)
	OrderRoutes(r)
	r.NoRoute(func(c *gin.Context) {
		c.JSON(404, Response{
			Success: false,
			Error:   "route not found",
		})
	})
	r.Run(":8080")
}
