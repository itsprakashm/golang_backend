package main

import (
	"encoding/hex"
	"log"
	"net/http"

	"crypto/md5"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

type Users struct {
	Id        int    `json:"id"`
	Firstname string `json:"firstname"  validate:"required,alpha"`
	Lastname  string `json:"lastname" validate:"required,alpha"`
	Email     string `json:"email" validate:"required,email"`
	Mobile    string `json:"mobile" validate:"required,numeric,len=10"`
	Password  string `json:"password" validate:"required,min=4"`
}

func signup(ctx *gin.Context) {
	
	var user Users
	if err := ctx.BindJSON(&user); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
	}
	passwordInByte := []byte(user.Password)

	// Compute the MD5 hash
	hashInBytes := md5.Sum(passwordInByte)

	err := validate.Struct(user)

	// Convert the hash byte array to a hexadecimal string
	passwordString := hex.EncodeToString(hashInBytes[:])
	stmt, err := Db.Prepare("insert into users (firstname,lastname,email,mobile,password) values (?,?,?,?,?)")
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		log.Printf("Insert error: %v", err)
	}
	_, err = stmt.Exec(user.Firstname, user.Lastname, user.Email, user.Mobile, passwordString)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		log.Printf("Insert error: %v", err)
	}
	ctx.JSON(http.StatusCreated, gin.H{"message": "User created successfully!"})
}
