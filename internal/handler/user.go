package handler

import (
	"myapi/internal/config"
	"myapi/internal/middleware"
	"myapi/internal/service"
	"myapi/pkg/response"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	svc *service.UserService
	cfg *config.JWTConfig
}

func NewUserHandler(svc *service.UserService, cfg *config.JWTConfig) *UserHandler {
	return &UserHandler{svc: svc, cfg: cfg}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req struct {
		Name     string `json:"name" binding:"required,min=2,max=50"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	user, err := h.svc.Register(req.Name, req.Email, req.Password)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	token, _ := middleware.GenerateToken(user.ID, user.Role, h.cfg.Secret, h.cfg.ExpireHours)
	response.Success(c, gin.H{"user": user, "token": token})
}

func (h *UserHandler) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	user, err := h.svc.Login(req.Email, req.Password)
	if err != nil {
		response.Unauthorized(c, err.Error())
		return
	}
	token, _ := middleware.GenerateToken(user.ID, user.Role, h.cfg.Secret, h.cfg.ExpireHours)
	response.Success(c, gin.H{"user": user, "token": token})
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := c.GetUint("userID")
	user, err := h.svc.GetByID(userID)
	if err != nil {
		response.NotFound(c, "用户不存在")
		return
	}
	response.Success(c, user)
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetUint("userID")
	var req struct {
		Name string `json:"name" binding:"required,min=2,max=50"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	user, err := h.svc.UpdateProfile(userID, req.Name)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, user)
}
