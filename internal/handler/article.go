package handler

import (
	"strconv"
	"myapi/internal/service"
	"myapi/pkg/response"
	"github.com/gin-gonic/gin"
)

type ArticleHandler struct {
	svc *service.ArticleService
}

func NewArticleHandler(svc *service.ArticleService) *ArticleHandler {
	return &ArticleHandler{svc: svc}
}

func (h *ArticleHandler) Create(c *gin.Context) {
	userID := c.GetUint("userID")
	var req struct {
		Title   string `json:"title" binding:"required,min=1,max=200"`
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	article, err := h.svc.Create(userID, req.Title, req.Content)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, article)
}

func (h *ArticleHandler) Get(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	article, err := h.svc.GetByID(uint(id))
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.Success(c, article)
}

func (h *ArticleHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	articles, total, err := h.svc.List(page, size)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, gin.H{"list": articles, "total": total, "page": page, "size": size})
}

func (h *ArticleHandler) Update(c *gin.Context) {
	userID := c.GetUint("userID")
	id, _ := strconv.Atoi(c.Param("id"))
	var req struct {
		Title   string `json:"title" binding:"required,min=1,max=200"`
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	article, err := h.svc.Update(uint(id), userID, req.Title, req.Content)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, article)
}

func (h *ArticleHandler) Delete(c *gin.Context) {
	userID := c.GetUint("userID")
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.svc.Delete(uint(id), userID); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, nil)
}
