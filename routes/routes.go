package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/library-management-system/controllers"
	"github.com/library-management-system/middleware"
	"gorm.io/gorm"
)

// SetupRouter 设置路由
func SetupRouter(db *gorm.DB) *gin.Engine {
	// 创建Gin路由
	r := gin.Default()

	// 创建控制器
	userController := controllers.NewUserController(db)
	bookController := controllers.NewBookController(db)
	authorController := controllers.NewAuthorController(db)

	// 创建限流器
	rateLimiter := middleware.NewRateLimiter()

	// 应用限流中间件
	r.Use(rateLimiter.RateLimiterMiddleware())

	// 公共路由
	public := r.Group("/api")
	{
		// 用户认证路由
		auth := public.Group("/auth")
		{
			auth.POST("/register", userController.Register)
			auth.POST("/login", userController.Login)
			auth.POST("/social-login", userController.SocialLogin)
		}

		// 图书查询路由
		books := public.Group("/books")
		{
			books.GET("", bookController.GetBooks)
			books.GET("/:id", bookController.GetBook)
		}

		// 作者查询路由
		authors := public.Group("/authors")
		{
			authors.GET("", authorController.GetAuthors)
			authors.GET("/:id", authorController.GetAuthor)
		}
	}

	// 需要认证的路由
	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		// 用户路由
		user := protected.Group("/user")
		{
			user.GET("/profile", userController.GetProfile)
			user.GET("/borrowings", userController.GetBorrowings)
		}

		// 借阅路由
		borrowing := protected.Group("/borrowings")
		{
			borrowing.POST("/borrow", bookController.BorrowBook)
			borrowing.POST("/return", bookController.ReturnBook)
		}
	}

	// 管理员路由
	admin := r.Group("/api/admin")
	admin.Use(middleware.AuthMiddleware(), middleware.AdminMiddleware())
	{
		// 图书管理路由
		books := admin.Group("/books")
		{
			books.POST("", bookController.CreateBook)
			books.PUT("/:id", bookController.UpdateBook)
			books.DELETE("/:id", bookController.DeleteBook)
		}

		// 作者管理路由
		authors := admin.Group("/authors")
		{
			authors.POST("", authorController.CreateAuthor)
			authors.PUT("/:id", authorController.UpdateAuthor)
			authors.DELETE("/:id", authorController.DeleteAuthor)
		}
	}

	return r
}