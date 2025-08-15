package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/library-management-system/models"
	"github.com/library-management-system/utils"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UserController 用户控制器
type UserController struct {
	DB *gorm.DB
}

// NewUserController 创建用户控制器
func NewUserController(db *gorm.DB) *UserController {
	return &UserController{DB: db}
}

// RegisterRequest 注册请求结构
type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// LoginRequest 登录请求结构
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// SocialLoginRequest 社交登录请求结构
type SocialLoginRequest struct {
	Token    string `json:"token" binding:"required"`
	Provider string `json:"provider" binding:"required,oneof=google apple"`
}

// Register 用户注册
func (uc *UserController) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查邮箱是否已存在
	var existingUser models.User
	result := uc.DB.Where("email = ?", req.Email).First(&existingUser)
	if result.RowsAffected > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "Email already exists"})
		return
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	// 创建用户
	user := models.User{
		Name:      req.Name,
		Email:     req.Email,
		Password:  string(hashedPassword),
		Role:      models.RoleUser,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	result = uc.DB.Create(&user)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	// 生成JWT令牌
	token, err := utils.GenerateToken(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "User registered successfully",
		"token":   token,
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}

// Login 用户登录
func (uc *UserController) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 查找用户
	var user models.User
	result := uc.DB.Where("email = ?", req.Email).First(&user)
	if result.Error != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// 验证密码
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// 生成JWT令牌
	token, err := utils.GenerateToken(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"token":   token,
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}

// SocialLogin 社交登录（Google/Apple）
func (uc *UserController) SocialLogin(c *gin.Context) {
	var req SocialLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 这里应该实现验证社交登录令牌的逻辑
	// 为了简化，我们假设令牌已经验证，并且我们有用户信息
	// 在实际应用中，你需要调用Google/Apple的API来验证令牌

	// 模拟用户信息
	userInfo := struct {
		ID    string
		Name  string
		Email string
	}{
		ID:    "social_id_123", // 这应该是从社交登录API获取的ID
		Name:  "Social User",   // 这应该是从社交登录API获取的名称
		Email: "social@example.com", // 这应该是从社交登录API获取的邮箱
	}

	// 查找或创建用户
	var user models.User
	var result *gorm.DB

	switch req.Provider {
	case "google":
		result = uc.DB.Where("google_id = ?", userInfo.ID).First(&user)
		if result.Error != nil {
			// 用户不存在，创建新用户
			user = models.User{
				Name:      userInfo.Name,
				Email:     userInfo.Email,
				GoogleID:  userInfo.ID,
				Role:      models.RoleUser,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
			result = uc.DB.Create(&user)
			if result.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
				return
			}
		}
	case "apple":
		result = uc.DB.Where("apple_id = ?", userInfo.ID).First(&user)
		if result.Error != nil {
			// 用户不存在，创建新用户
			user = models.User{
				Name:      userInfo.Name,
				Email:     userInfo.Email,
				AppleID:   userInfo.ID,
				Role:      models.RoleUser,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
			result = uc.DB.Create(&user)
			if result.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
				return
			}
		}
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid provider"})
		return
	}

	// 生成JWT令牌
	token, err := utils.GenerateToken(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Social login successful",
		"token":   token,
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}

// GetProfile 获取用户个人资料
func (uc *UserController) GetProfile(c *gin.Context) {
	// 从上下文获取用户ID
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// 查找用户
	var user models.User
	result := uc.DB.First(&user, userID)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}

// GetBorrowings 获取用户借阅记录
func (uc *UserController) GetBorrowings(c *gin.Context) {
	// 从上下文获取用户ID
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// 查询用户的借阅记录
	var borrowings []models.Borrowing
	result := uc.DB.Where("user_id = ?", userID).Preload("BookCopy").Preload("BookCopy.Book").Find(&borrowings)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch borrowings"})
		return
	}

	// 格式化响应
	var borrowingsResponse []gin.H
	for _, borrowing := range borrowings {
		borrowingsResponse = append(borrowingsResponse, gin.H{
			"id":           borrowing.ID,
			"book_title":   borrowing.BookCopy.Book.Title,
			"book_isbn":    borrowing.BookCopy.Book.ISBN,
			"copy_number":  borrowing.BookCopy.CopyNumber,
			"borrow_date":  borrowing.BorrowDate,
			"due_date":     borrowing.DueDate,
			"return_date":  borrowing.ReturnDate,
			"status":       borrowing.Status,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"borrowings": borrowingsResponse,
	})
}