package main

import "github.com/gin-gonic/gin"

func UserRoutes(r *gin.Engine) {
	r.GET("/user/:id", GetUser)
	r.GET("/users", AllUsers)
	r.POST("/adduser", AddUser)

	r.PUT("/updateuser/:id", UpdateUser)

	r.DELETE("/deleteid/:id", DeleteUser)

	r.GET("/getusers", AllUsersFromDB)
}
