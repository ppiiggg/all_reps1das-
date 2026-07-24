package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	"myapi/internal/config"
	"myapi/internal/handler"
	"myapi/internal/middleware"
	"myapi/internal/model"
	"myapi/internal/repository"
	"myapi/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	// 1. 配置
	cfg := config.Load()

	// 2. 日志
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	// 3. 数据库
	db, err := gorm.Open(postgres.Open(cfg.Database.DSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		log.Fatal("数据库连接失败:", err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Hour)
	db.AutoMigrate(&model.User{}, &model.Article{})

	// 4. 依赖注入
	userRepo := repository.NewUserRepo(db)
	userSvc := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userSvc, &cfg.JWT)

	articleRepo := repository.NewArticleRepo(db)
	articleSvc := service.NewArticleService(articleRepo)
	articleHandler := handler.NewArticleHandler(articleSvc)

	// 5. 路由
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(middleware.Recovery(), middleware.CORS())

	// 公开
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	r.POST("/api/v1/register", userHandler.Register)
	r.POST("/api/v1/login", userHandler.Login)

	// 认证
	auth := r.Group("/api/v1")
	auth.Use(middleware.Auth(cfg.JWT.Secret))
	{
		auth.GET("/profile", userHandler.GetProfile)
		auth.PUT("/profile", userHandler.UpdateProfile)

		auth.GET("/articles", articleHandler.List)
		auth.POST("/articles", articleHandler.Create)
		auth.GET("/articles/:id", articleHandler.Get)
		auth.PUT("/articles/:id", articleHandler.Update)
		auth.DELETE("/articles/:id", articleHandler.Delete)
	}

	// 6. 启动
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	slog.Info("server starting", "addr", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal("启动失败:", err)
	}
}
