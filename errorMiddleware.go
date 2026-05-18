package main

import (
	"github.com/gin-gonic/gin"
)

type AppError struct {
	Message string
	Code    int
}

func (e *AppError) Error() string {
	return e.Message
}

// ---------------- MIDDLEWARES ----------------

// Error middleware (handles c.Error())
func ErrorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			if appErr, ok := err.(*AppError); ok {
				c.JSON(appErr.Code, Response{
					Success: false,
					Error:   appErr.Message,
				})
				return
			}

			c.JSON(500, Response{
				Success: false,
				Error:   err.Error(),
			})
		}
	}
}

// Panic recovery middleware
func RecoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				c.JSON(500, Response{
					Success: false,
					Error:   "internal server error",
				})
				c.Abort()
			}
		}()

		c.Next()
	}
}
