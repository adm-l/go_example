package main

import "github.com/gin-gonic/gin"

func GetUser(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.Error(&AppError{
			Message: "id is required",
			Code:    400,
		})
	}
	for _, u := range data {
		if u.ID == id {
			SuccessResponse(c, "User retrieved successfully", u)
			return
		}
	}
	c.Error(&AppError{
		Message: "User not found",
		Code:    404,
	})

}

func AllUsers(c *gin.Context) {

	SuccessResponse(c, "Users retrieved successfully", data)

}
func AddUser(c *gin.Context) {
	var newUser user
	c.BindJSON(&newUser)
	data = append(data, newUser)
	SuccessResponse(c, "User added successfully", newUser)
}

func UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var updatedUser user
	c.BindJSON(&updatedUser)
	for i, u := range data {
		if u.ID == id {
			data[i] = updatedUser
			break
		}
	}
	SuccessResponse(c, "User updated successfully", nil)
}

func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	for i, u := range data {
		if u.ID == id {
			data = append(data[:i], data[i+1:]...)
			break
		}
	}
	SuccessResponse(c, "User deleted successfully", nil)
}

func AllUsersFromDB(c *gin.Context) {
	rows, err := DB.Query("SELECT *  FROM orders.orders limit 100")
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var users []map[string]interface{}

	for rows.Next() {
		var id int
		var userid string

		rows.Scan(&id, &userid)

		users = append(users, map[string]interface{}{
			"id":   id,
			"name": userid,
		})
	}

	c.JSON(200, users)
}
