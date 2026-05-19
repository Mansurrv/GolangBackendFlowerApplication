package server

import (
	"net/http"
	"strings"

	authUC "FlowerApplication/internal/usecase/auth"
	"FlowerApplication/internal/usecase/errs"
	"github.com/gin-gonic/gin"
)

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	City     string `json:"city"`
	Role     string `json:"role"`
	Phone    string `json:"phone"`
	ShopName string `json:"shopName"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type resetPasswordRequest struct {
	Email       string `json:"email"`
	NewPassword string `json:"newPassword"`
}

func (a *App) handleAuthRegister(c *gin.Context) {
	var payload registerRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.AuthUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Auth usecase not configured"})
		return
	}

	out, err := a.AuthUC.Register(ctx, authUC.RegisterInput{
		Name:     payload.Name,
		Email:    payload.Email,
		Password: payload.Password,
		City:     payload.City,
		Role:     payload.Role,
		Phone:    payload.Phone,
		ShopName: payload.ShopName,
	})
	if err != nil {
		switch err {
		case errs.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"message": "Validation error"})
		case errs.ErrAlreadyExists:
			c.JSON(http.StatusBadRequest, gin.H{"message": "User already exists"})
		case errs.ErrHashFailed:
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to hash password"})
		default:
			// Сохраняем старое поведение: ошибки Mongo/другие пробрасывались как err.Error()
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "User registered successfully",
		"user": gin.H{
			"id":       out.ID,
			"name":     out.Name,
			"email":    out.Email,
			"role":     out.Role,
			"city":     out.City,
			"phone":    out.Phone,
			"shopName": out.ShopName,
		},
	})
}

func (a *App) handleAuthLogin(c *gin.Context) {
	var payload loginRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	payload.Email = strings.TrimSpace(payload.Email)
	payload.Password = strings.TrimSpace(payload.Password)
	if payload.Email == "" || payload.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid credentials"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.AuthUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Auth usecase not configured"})
		return
	}

	out, err := a.AuthUC.Login(ctx, authUC.LoginInput{
		Email:    payload.Email,
		Password: payload.Password,
	})
	if err != nil {
		switch err {
		case errs.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid credentials"})
		case errs.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
		case errs.ErrUnauthorized:
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Wrong password"})
		case errs.ErrTokenIssueFailed:
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to sign token"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": out.Token,
		"user": gin.H{
			"id":    out.User.ID,
			"name":  out.User.Name,
			"email": out.User.Email,
			"role":  out.User.Role,
			"city":  out.User.City,
		},
	})
}

func (a *App) handleResetPassword(c *gin.Context) {
	var payload resetPasswordRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	payload.Email = strings.TrimSpace(payload.Email)
	if payload.Email == "" || payload.NewPassword == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Email and new password are required"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.AuthUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Auth usecase not configured"})
		return
	}

	err := a.AuthUC.ResetPassword(ctx, authUC.ResetPasswordInput{
		Email:       payload.Email,
		NewPassword: payload.NewPassword,
	})
	if err != nil {
		switch err {
		case errs.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"message": "Email and new password are required"})
		case errs.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
		case errs.ErrHashFailed:
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to hash password"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Password updated successfully"})
}
