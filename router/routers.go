package router

import (
	"vcost/api/handler"
	"vcost/config"
	"vcost/global"
	"vcost/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title VCost API
// @version 1.0
// @description 个人记账系统API文档
// @BasePath /api/v1
// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
// @description JWT认证令牌

func InitRouter() *gin.Engine {
	var r = gin.Default()
	r.Use(config.Cors()) // 如需跨域可以打开
	r.Use(gin.Recovery())
	r.Use(middleware.APIRateLimit()) // 添加API速率限制中间件
	gin.SetMode(config.ServerConfig.RunMode)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "ok",
		})
	})

	v1 := r.Group("/api/v1")
	{
		// 无需鉴权的接口
		userHandler := handler.NewUserHandler(global.GormDb)
		userNoAuthGroup := v1.Group("/user")
		{
			// 登录和注册接口添加更严格的速率限制
			userNoAuthGroup.POST("/login", middleware.LoginRateLimit(), userHandler.Login)
			userNoAuthGroup.POST("/register", middleware.LoginRateLimit(), userHandler.Register)
			userNoAuthGroup.POST("/refresh-token", userHandler.RefreshToken) // 新增刷新令牌接口
		}

		// 需要鉴权的用户接口
		userAuthGroup := v1.Group("/user", middleware.JWTMiddlewareWithDB(global.GormDb))
		{
			userAuthGroup.GET("/info", userHandler.GetUserInfo)
			userAuthGroup.PUT("/update", userHandler.UpdateUserInfo)      // 新增
			userAuthGroup.POST("/change-pwd", userHandler.ChangePassword) // 新增
		}

		// 账单接口（需要鉴权）
		billHandler := handler.NewBillHandler(global.GormDb)
		billGroup := v1.Group("/bill", middleware.JWTMiddlewareWithDB(global.GormDb))
		{
			billGroup.POST("", billHandler.CreateBill)
			billGroup.POST("/query", billHandler.QueryBill)
			billGroup.GET("/:id", billHandler.GetBillDetail) // 新增
			billGroup.PUT("/:id", billHandler.UpdateBill)    // 新增
			billGroup.DELETE("/:id", billHandler.DeleteBill) // 新增
		}

		// 账本接口（需要鉴权）
		ledgerHandler := handler.NewLedgerHandler(global.GormDb)
		ledgerGroup := v1.Group("/ledger", middleware.JWTMiddlewareWithDB(global.GormDb))
		{
			ledgerGroup.POST("", ledgerHandler.CreateLedger)
			ledgerGroup.GET("", ledgerHandler.ListLedger)
			ledgerGroup.GET("/:id", ledgerHandler.GetLedgerDetail)
			ledgerGroup.PUT("/:id", ledgerHandler.UpdateLedger)
			ledgerGroup.DELETE("/:id", ledgerHandler.DeleteLedger)
			ledgerGroup.POST("/share", ledgerHandler.ShareLedger)
			ledgerGroup.DELETE("/share/:id", ledgerHandler.CancelShare)
		}

		// 分类接口（需要鉴权）
		categoryHandler := handler.NewCategoryHandler(global.GormDb)
		categoryGroup := v1.Group("/category", middleware.JWTMiddlewareWithDB(global.GormDb))
		{
			categoryGroup.POST("", categoryHandler.CreateCategory)
			categoryGroup.GET("", categoryHandler.ListCategory)
			categoryGroup.PUT("/:id", categoryHandler.UpdateCategory)
			categoryGroup.DELETE("/:id", categoryHandler.DeleteCategory)
		}

		// 账户接口（需要鉴权）
		accountHandler := handler.NewAccountHandler(global.GormDb)
		accountGroup := v1.Group("/account", middleware.JWTMiddlewareWithDB(global.GormDb))
		{
			accountGroup.POST("", accountHandler.CreateAccount)
			accountGroup.GET("", accountHandler.ListAccount)
			accountGroup.PUT("/:id", accountHandler.UpdateAccount)
			accountGroup.DELETE("/:id", accountHandler.DeleteAccount)
		}

		// 标签接口（需要鉴权）
		tagHandler := handler.NewTagHandler(global.GormDb)
		tagGroup := v1.Group("/tag", middleware.JWTMiddlewareWithDB(global.GormDb))
		{
			tagGroup.POST("", tagHandler.CreateTag)
			tagGroup.GET("", tagHandler.ListTag)
			tagGroup.PUT("/:id", tagHandler.UpdateTag)
			tagGroup.DELETE("/:id", tagHandler.DeleteTag)
		}

		// 周期账单接口（需要鉴权）
		cycleBillHandler := handler.NewCycleBillHandler(global.GormDb)
		cycleBillGroup := v1.Group("/cycle-bill", middleware.JWTMiddlewareWithDB(global.GormDb))
		{
			cycleBillGroup.POST("", cycleBillHandler.CreateCycleBill)
			cycleBillGroup.GET("", cycleBillHandler.QueryCycleBill)
			cycleBillGroup.PUT("/:id", cycleBillHandler.UpdateCycleBillStatus)
			cycleBillGroup.DELETE("/:id", cycleBillHandler.DeleteCycleBill)
		}

		// 分期账单接口（需要鉴权）
		installmentHandler := handler.NewInstallmentHandler(global.GormDb)
		installmentGroup := v1.Group("/installment", middleware.JWTMiddlewareWithDB(global.GormDb))
		{
			installmentGroup.POST("", installmentHandler.CreateInstallment)
			installmentGroup.GET("", installmentHandler.QueryInstallment)
			installmentGroup.POST("/:id/repay", installmentHandler.RepayInstallment)
		}

		// 预算接口（需要鉴权）
		budgetHandler := handler.NewBudgetHandler(global.GormDb)
		budgetGroup := v1.Group("/budget", middleware.JWTMiddlewareWithDB(global.GormDb))
		{
			budgetGroup.POST("", budgetHandler.CreateBudget)
			budgetGroup.GET("", budgetHandler.QueryBudget)
			budgetGroup.PUT("/:id", budgetHandler.UpdateBudget)
			budgetGroup.DELETE("/:id", budgetHandler.DeleteBudget)
		}

		// 统计接口（需要鉴权）
		statHandler := handler.NewStatHandler(global.GormDb)
		statGroup := v1.Group("/stat", middleware.JWTMiddlewareWithDB(global.GormDb))
		{
			statGroup.GET("/overview", statHandler.GetOverview)
			statGroup.GET("/category", statHandler.GetCategoryStat)
			statGroup.GET("/account", statHandler.GetAccountStat)
		}
	}

	// Swagger路由
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.DefaultModelsExpandDepth(-1)))

	return r
}
