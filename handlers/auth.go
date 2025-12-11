package handlers

import (
    "jwt-auth-api/models"
    "jwt-auth-api/utils"
    "net/http"

    "github.com/gin-gonic/gin"
    "golang.org/x/crypto/bcrypt"
)

// Simulasi database in-memory
var users = make(map[string]models.User)
var userID uint = 1

// Register handler
func Register(c *gin.Context) {
    var req models.RegisterRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Cek apakah username sudah ada
    if _, exists := users[req.Username]; exists {
        c.JSON(http.StatusConflict, gin.H{"error": "Username already exists"})
        return
    }

    // Hash password
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
        return
    }

    // Simpan user
    user := models.User{
        ID:       userID,
        Username: req.Username,
        Password: string(hashedPassword),
    }
    users[req.Username] = user
    userID++

    c.JSON(http.StatusCreated, gin.H{
        "message": "User registered successfully",
        "user": gin.H{
            "id":       user.ID,
            "username": user.Username,
        },
    })
}

// Login handler
func Login(c *gin.Context) {
    var req models.LoginRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Cek user
    user, exists := users[req.Username]
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
        return
    }

    // Verifikasi password
    err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
        return
    }

    // Generate JWT token
    token, err := utils.GenerateToken(user.ID, user.Username)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
        return
    }

    c.JSON(http.StatusOK, models.LoginResponse{
        Token: token,
        User: models.User{
            ID:       user.ID,
            Username: user.Username,
        },
    })
}

// GetProfile handler untuk endpoint protected
func GetProfile(c *gin.Context) {
    // Ambil user dari context (sudah di-set oleh middleware)
    userID, exists := c.Get("userID")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
        return
    }

    username, _ := c.Get("username")

    c.JSON(http.StatusOK, gin.H{
        "message": "Access granted to protected resource",
        "user": gin.H{
            "id":       userID,
            "username": username,
        },
    })
}