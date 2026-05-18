package main

import "github.com/gin-gonic/gin"

func OrderRoutes(r *gin.Engine) {
	r.POST("/upload", UploadFile)
	r.GET("/order/:id", GetOrder)
	r.GET("/orders", AllOrders)
	r.POST("/addorder", AddOrder)

	r.PUT("/updateorder/:id", UpdateOrder)

	r.DELETE("/deleteorder/:id", DeleteOrder)
}
