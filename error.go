package main

import "github.com/gin-gonic/gin"

func SuccessResponse(c *gin.Context, message string, data interface{}) {
	c.JSON(200, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func ErrorResponse(c *gin.Context, code int, message string, err string) {
	c.JSON(code, Response{
		Success: false,
		Message: message,
		Error:   err,
	})
}
