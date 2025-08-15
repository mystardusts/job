package controllers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/library-management-system/models"
	"gorm.io/gorm"
)

// AuthorController 作者控制器
type AuthorController struct {
	DB *gorm.DB
}

// NewAuthorController 创建作者控制器
func NewAuthorController(db *gorm.DB) *AuthorController {
	return &AuthorController{DB: db}
}

// CreateAuthorRequest 创建作者请求结构
type CreateAuthorRequest struct {
	Name      string `json:"name" binding:"required"`
	Biography string `json:"biography"`
}

// UpdateAuthorRequest 更新作者请求结构
type UpdateAuthorRequest struct {
	Name      string `json:"name"`
	Biography string `json:"biography"`
}

// CreateAuthor 创建作者
func (ac *AuthorController) CreateAuthor(c *gin.Context) {
	var req CreateAuthorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查作者是否已存在
	var existingAuthor models.Author
	result := ac.DB.Where("name = ?", req.Name).First(&existingAuthor)
	if result.RowsAffected > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "Author with this name already exists"})
		return
	}

	// 创建作者
	author := models.Author{
		Name:      req.Name,
		Biography: req.Biography,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	result = ac.DB.Create(&author)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create author"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":   "Author created successfully",
		"author_id": author.ID,
	})
}

// GetAuthors 获取所有作者
func (ac *AuthorController) GetAuthors(c *gin.Context) {
	// 分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	// 搜索参数
	name := c.Query("name")

	// 构建查询
	query := ac.DB.Model(&models.Author{})

	// 应用过滤条件
	if name != "" {
		query = query.Where("name LIKE ?", "%"+name+"%")
	}

	// 计算总数
	var total int64
	query.Count(&total)

	// 分页
	offset := (page - 1) * pageSize
	var authors []models.Author
	result := query.Offset(offset).Limit(pageSize).Find(&authors)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch authors"})
		return
	}

	// 格式化响应
	var authorsResponse []gin.H
	for _, author := range authors {
		authorsResponse = append(authorsResponse, gin.H{
			"id":        author.ID,
			"name":      author.Name,
			"biography": author.Biography,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"authors":     authorsResponse,
		"total":       total,
		"page":        page,
		"page_size":   pageSize,
		"total_pages": (int(total) + pageSize - 1) / pageSize,
	})
}

// GetAuthor 获取单个作者
func (ac *AuthorController) GetAuthor(c *gin.Context) {
	// 获取作者ID
	authorID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid author ID"})
		return
	}

	// 查询作者
	var author models.Author
	result := ac.DB.Preload("Books").First(&author, authorID)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Author not found"})
		return
	}

	// 格式化图书
	var books []gin.H
	for _, book := range author.Books {
		books = append(books, gin.H{
			"id":    book.ID,
			"title": book.Title,
			"isbn":  book.ISBN,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"author": gin.H{
			"id":        author.ID,
			"name":      author.Name,
			"biography": author.Biography,
			"books":     books,
		},
	})
}

// UpdateAuthor 更新作者
func (ac *AuthorController) UpdateAuthor(c *gin.Context) {
	// 获取作者ID
	authorID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid author ID"})
		return
	}

	// 解析请求
	var req UpdateAuthorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 查询作者
	var author models.Author
	result := ac.DB.First(&author, authorID)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Author not found"})
		return
	}

	// 更新作者信息
	if req.Name != "" {
		// 检查名称是否已被其他作者使用
		var existingAuthor models.Author
		result = ac.DB.Where("name = ? AND id != ?", req.Name, authorID).First(&existingAuthor)
		if result.RowsAffected > 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "Author with this name already exists"})
			return
		}

		author.Name = req.Name
	}

	if req.Biography != "" {
		author.Biography = req.Biography
	}

	author.UpdatedAt = time.Now()

	result = ac.DB.Save(&author)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update author"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Author updated successfully",
	})
}

// DeleteAuthor 删除作者
func (ac *AuthorController) DeleteAuthor(c *gin.Context) {
	// 获取作者ID
	authorID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid author ID"})
		return
	}

	// 检查作者是否存在
	var author models.Author
	result := ac.DB.First(&author, authorID)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Author not found"})
		return
	}

	// 检查作者是否有关联的图书
	var booksCount int64
	booksCount = ac.DB.Model(&author).Association("Books").Count()

	if booksCount > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "Cannot delete author with associated books"})
		return
	}

	// 删除作者
	result = ac.DB.Delete(&author)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete author"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Author deleted successfully",
	})
}
