package controllers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/library-management-system/models"
	"gorm.io/gorm"
)

// BookController 图书控制器
type BookController struct {
	DB *gorm.DB
}

// NewBookController 创建图书控制器
func NewBookController(db *gorm.DB) *BookController {
	return &BookController{DB: db}
}

// CreateBookRequest 创建图书请求结构
type CreateBookRequest struct {
	Title       string `json:"title" binding:"required"`
	ISBN        string `json:"isbn" binding:"required"`
	Description string `json:"description"`
	Publisher   string `json:"publisher"`
	PublishYear int    `json:"publish_year"`
	Authors     []struct {
		ID   uint   `json:"id,omitempty"`
		Name string `json:"name,omitempty"`
	} `json:"authors"`
	CopiesCount int `json:"copies_count" binding:"required,min=1"`
}

// UpdateBookRequest 更新图书请求结构
type UpdateBookRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Publisher   string `json:"publisher"`
	PublishYear int    `json:"publish_year"`
	Authors     []struct {
		ID   uint   `json:"id,omitempty"`
		Name string `json:"name,omitempty"`
	} `json:"authors"`
}

// BorrowBookRequest 借阅图书请求结构
type BorrowBookRequest struct {
	BookID     uint      `json:"book_id" binding:"required"`
	DueDate    time.Time `json:"due_date" binding:"required"`
	CopyNumber int       `json:"copy_number,omitempty"`
}

// ReturnBookRequest 归还图书请求结构
type ReturnBookRequest struct {
	BorrowingID uint `json:"borrowing_id" binding:"required"`
}

// CreateBook 创建新书
func (bc *BookController) CreateBook(c *gin.Context) {
	var req CreateBookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查ISBN是否已存在
	var existingBook models.Book
	result := bc.DB.Where("isbn = ?", req.ISBN).First(&existingBook)
	if result.RowsAffected > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "Book with this ISBN already exists"})
		return
	}

	// 开始事务
	tx := bc.DB.Begin()

	// 创建图书
	book := models.Book{
		Title:       req.Title,
		ISBN:        req.ISBN,
		Description: req.Description,
		Publisher:   req.Publisher,
		PublishYear: req.PublishYear,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := tx.Create(&book).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create book"})
		return
	}

	// 处理作者
	for _, authorReq := range req.Authors {
		var author models.Author

		if authorReq.ID > 0 {
			// 使用现有作者
			if err := tx.First(&author, authorReq.ID).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusBadRequest, gin.H{"error": "Author not found"})
				return
			}
		} else if authorReq.Name != "" {
			// 查找或创建作者
			result := tx.Where("name = ?", authorReq.Name).FirstOrCreate(&author, models.Author{
				Name:      authorReq.Name,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			})
			if result.Error != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create author"})
				return
			}
		} else {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": "Author ID or name is required"})
			return
		}

		// 添加作者关联
		if err := tx.Model(&book).Association("Authors").Append(&author); err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to associate author with book"})
			return
		}
	}

	// 创建图书副本
	for i := 1; i <= req.CopiesCount; i++ {
		copy := models.BookCopy{
			BookID:     book.ID,
			CopyNumber: i,
			Status:     "available",
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}

		if err := tx.Create(&copy).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create book copy"})
			return
		}
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit transaction"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Book created successfully",
		"book_id": book.ID,
	})
}

// GetBooks 获取所有图书
func (bc *BookController) GetBooks(c *gin.Context) {
	// 分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	// 搜索参数
	title := c.Query("title")
	isbn := c.Query("isbn")
	author := c.Query("author")

	// 构建查询
	query := bc.DB.Model(&models.Book{}).Preload("Authors").Preload("Copies")

	// 应用过滤条件
	if title != "" {
		query = query.Where("title LIKE ?", "%"+title+"%")
	}
	if isbn != "" {
		query = query.Where("isbn LIKE ?", "%"+isbn+"%")
	}
	if author != "" {
		query = query.Joins("JOIN book_authors ON books.id = book_authors.book_id").Joins("JOIN authors ON authors.id = book_authors.author_id").Where("authors.name LIKE ?", "%"+author+"%")
	}

	// 计算总数
	var total int64
	query.Count(&total)

	// 分页
	offset := (page - 1) * pageSize
	var books []models.Book
	result := query.Offset(offset).Limit(pageSize).Find(&books)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch books"})
		return
	}

	// 格式化响应
	var booksResponse []gin.H
	for _, book := range books {
		// 格式化作者
		var authors []gin.H
		for _, author := range book.Authors {
			authors = append(authors, gin.H{
				"id":   author.ID,
				"name": author.Name,
			})
		}

		// 计算可用副本数量
		availableCopies := 0
		for _, copy := range book.Copies {
			if copy.Status == "available" {
				availableCopies++
			}
		}

		booksResponse = append(booksResponse, gin.H{
			"id":               book.ID,
			"title":            book.Title,
			"isbn":             book.ISBN,
			"description":      book.Description,
			"publisher":        book.Publisher,
			"publish_year":     book.PublishYear,
			"authors":          authors,
			"total_copies":     len(book.Copies),
			"available_copies": availableCopies,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"books":      booksResponse,
		"total":      total,
		"page":       page,
		"page_size":  pageSize,
		"total_pages": (int(total) + pageSize - 1) / pageSize,
	})
}

// GetBook 获取单本图书
func (bc *BookController) GetBook(c *gin.Context) {
	// 获取图书ID
	bookID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	// 查询图书
	var book models.Book
	result := bc.DB.Preload("Authors").Preload("Copies").First(&book, bookID)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	// 格式化作者
	var authors []gin.H
	for _, author := range book.Authors {
		authors = append(authors, gin.H{
			"id":   author.ID,
			"name": author.Name,
		})
	}

	// 格式化副本
	var copies []gin.H
	availableCopies := 0
	for _, copy := range book.Copies {
		copies = append(copies, gin.H{
			"id":          copy.ID,
			"copy_number": copy.CopyNumber,
			"status":      copy.Status,
		})

		if copy.Status == "available" {
			availableCopies++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"book": gin.H{
			"id":               book.ID,
			"title":            book.Title,
			"isbn":             book.ISBN,
			"description":      book.Description,
			"publisher":        book.Publisher,
			"publish_year":     book.PublishYear,
			"authors":          authors,
			"copies":           copies,
			"total_copies":     len(book.Copies),
			"available_copies": availableCopies,
		},
	})
}

// UpdateBook 更新图书
func (bc *BookController) UpdateBook(c *gin.Context) {
	// 获取图书ID
	bookID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	// 解析请求
	var req UpdateBookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 查询图书
	var book models.Book
	result := bc.DB.First(&book, bookID)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	// 开始事务
	tx := bc.DB.Begin()

	// 更新图书信息
	if req.Title != "" {
		book.Title = req.Title
	}
	if req.Description != "" {
		book.Description = req.Description
	}
	if req.Publisher != "" {
		book.Publisher = req.Publisher
	}
	if req.PublishYear != 0 {
		book.PublishYear = req.PublishYear
	}
	book.UpdatedAt = time.Now()

	if err := tx.Save(&book).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update book"})
		return
	}

	// 如果提供了作者，更新作者关联
	if len(req.Authors) > 0 {
		// 清除现有作者关联
		if err := tx.Model(&book).Association("Authors").Clear(); err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to clear authors"})
			return
		}

		// 添加新的作者关联
		for _, authorReq := range req.Authors {
			var author models.Author

			if authorReq.ID > 0 {
				// 使用现有作者
				if err := tx.First(&author, authorReq.ID).Error; err != nil {
					tx.Rollback()
					c.JSON(http.StatusBadRequest, gin.H{"error": "Author not found"})
					return
				}
			} else if authorReq.Name != "" {
				// 查找或创建作者
				result := tx.Where("name = ?", authorReq.Name).FirstOrCreate(&author, models.Author{
					Name:      authorReq.Name,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				})
				if result.Error != nil {
					tx.Rollback()
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create author"})
					return
				}
			} else {
				tx.Rollback()
				c.JSON(http.StatusBadRequest, gin.H{"error": "Author ID or name is required"})
				return
			}

			// 添加作者关联
			if err := tx.Model(&book).Association("Authors").Append(&author); err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to associate author with book"})
				return
			}
		}
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit transaction"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Book updated successfully",
	})
}

// DeleteBook 删除图书
func (bc *BookController) DeleteBook(c *gin.Context) {
	// 获取图书ID
	bookID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	// 检查图书是否存在
	var book models.Book
	result := bc.DB.First(&book, bookID)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	// 检查是否有未归还的借阅
	var activeBorrowingsCount int64
	bc.DB.Model(&models.Borrowing{}).Joins("JOIN book_copies ON borrowings.book_copy_id = book_copies.id").Where("book_copies.book_id = ? AND borrowings.status = ?", bookID, "borrowed").Count(&activeBorrowingsCount)

	if activeBorrowingsCount > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "Cannot delete book with active borrowings"})
		return
	}

	// 开始事务
	tx := bc.DB.Begin()

	// 删除图书副本
	if err := tx.Where("book_id = ?", bookID).Delete(&models.BookCopy{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete book copies"})
		return
	}

	// 清除作者关联
	if err := tx.Model(&book).Association("Authors").Clear(); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to clear authors"})
		return
	}

	// 删除图书
	if err := tx.Delete(&book).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete book"})
		return
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit transaction"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Book deleted successfully",
	})
}

// BorrowBook 借阅图书
func (bc *BookController) BorrowBook(c *gin.Context) {
	// 获取用户ID
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// 解析请求
	var req BorrowBookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查图书是否存在
	var book models.Book
	result := bc.DB.First(&book, req.BookID)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	// 查找可用的图书副本
	var bookCopy models.BookCopy
	query := bc.DB.Where("book_id = ? AND status = ?", req.BookID, "available")

	// 如果指定了副本编号，则查找特定副本
	if req.CopyNumber > 0 {
		query = query.Where("copy_number = ?", req.CopyNumber)
	}

	result = query.First(&bookCopy)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "No available copies found"})
		return
	}

	// 开始事务
	tx := bc.DB.Begin()

	// 创建借阅记录
	borrowing := models.Borrowing{
		UserID:     userID.(uint),
		BookCopyID: bookCopy.ID,
		BorrowDate: time.Now(),
		DueDate:    req.DueDate,
		Status:     "borrowed",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := tx.Create(&borrowing).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create borrowing record"})
		return
	}

	// 更新图书副本状态
	bookCopy.Status = "borrowed"
	bookCopy.UpdatedAt = time.Now()

	if err := tx.Save(&bookCopy).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update book copy status"})
		return
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit transaction"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "Book borrowed successfully",
		"borrowing_id": borrowing.ID,
		"book_title":   book.Title,
		"copy_number":  bookCopy.CopyNumber,
		"borrow_date":  borrowing.BorrowDate,
		"due_date":     borrowing.DueDate,
	})
}

// ReturnBook 归还图书
func (bc *BookController) ReturnBook(c *gin.Context) {
	// 获取用户ID
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// 解析请求
	var req ReturnBookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 查找借阅记录
	var borrowing models.Borrowing
	result := bc.DB.Where("id = ? AND user_id = ? AND status = ?", req.BorrowingID, userID, "borrowed").First(&borrowing)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Borrowing record not found or not active"})
		return
	}

	// 查找图书副本
	var bookCopy models.BookCopy
	result = bc.DB.First(&bookCopy, borrowing.BookCopyID)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Book copy not found"})
		return
	}

	// 开始事务
	tx := bc.DB.Begin()

	// 更新借阅记录
	now := time.Now()
	borrowing.ReturnDate = &now
	borrowing.Status = "returned"
	borrowing.UpdatedAt = now

	if err := tx.Save(&borrowing).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update borrowing record"})
		return
	}

	// 更新图书副本状态
	bookCopy.Status = "available"
	bookCopy.UpdatedAt = now

	if err := tx.Save(&bookCopy).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update book copy status"})
		return
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit transaction"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Book returned successfully",
		"return_date": borrowing.ReturnDate,
	})
}