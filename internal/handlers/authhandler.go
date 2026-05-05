package handlers

import (
	"authSys/internal/DB"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func CreateAccount(C *gin.Context) {
	var NewUser DB.User
	err := C.ShouldBindJSON(&NewUser)
	if err != nil {
		C.JSON(http.StatusBadRequest, gin.H{
			"status":  "Fail",
			"message": "Bad Request",
		})
		return
	}
	if err := NewUser.GenerateHash(); err != nil {
		C.JSON(http.StatusNotAcceptable, gin.H{
			"status":  "Failed",
			"message": "Failed to generate Hash",
		})
		return
	} else {
		DB.Users = append(DB.Users, NewUser)
		C.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": "Created New User",
		})
		return
	}
}
func GetUsers(c *gin.Context) {
	if DB.Users == nil {
		c.JSON(http.StatusNoContent, gin.H{
			"message": "Database Empty",
		})
	}
	c.JSON(http.StatusFound, DB.Users)
	return
}

func LoginUser(C *gin.Context) {
	firstname := C.PostForm("firstname")
	lastname := C.PostForm("lastname")
	loginpassword := C.PostForm("password")
	for _, eachUser := range DB.Users {
		if eachUser.Firstname == firstname && eachUser.Lastname == lastname {
			err := bcrypt.CompareHashAndPassword([]byte(eachUser.Password), []byte(loginpassword))
			if err == nil {
				C.JSON(http.StatusAccepted, gin.H{
					"status":  "success",
					"message": "Successfully Authenticated",
				})
				return
			} else {
				C.JSON(http.StatusUnauthorized, gin.H{
					"status":  "failed",
					"message": "Wrong Password",
				})
				return
			}
		}
	}
}
