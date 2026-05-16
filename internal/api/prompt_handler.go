package api

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"prompttrack/internal/model"
	"prompttrack/internal/service"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"message"`
	Data interface{} `json:"data,omitempty"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code: 0,
		Msg:  "success",
		Data: data,
	})
}

func Error(c *gin.Context, httpStatus int, msg string) {
	c.JSON(httpStatus, Response{
		Code: httpStatus,
		Msg:  msg,
	})
}

func handleServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		Error(c, http.StatusNotFound, "Prompt not found")
	case errors.Is(err, service.ErrEmptyUpdate):
		Error(c, http.StatusBadRequest, "No fields to update")
	case errors.Is(err, service.ErrEmptyString):
		Error(c, http.StatusBadRequest, "Empty string is not allowed")
	case errors.Is(err, service.ErrInvalidArgument):
		Error(c, http.StatusBadRequest, "Invalid argument")
	default:
		log.Printf("internal service error: %v", err)
		Error(c, http.StatusInternalServerError, "Internal server error, please try again later")
	}
}

func parseID(c *gin.Context) (uint, error) {
	id := c.Param("id")

	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		return 0, err
	}

	if idUint == 0 {
		return 0, service.ErrInvalidArgument
	}

	return uint(idUint), nil
}

func CreatePromptHandler(c *gin.Context) {
	var req struct {
		Content   string   `json:"content" binding:"required"`
		Title     string   `json:"title" binding:"required"`
		ModelName string   `json:"model_name" binding:"required"`
		Score     *float64 `json:"score" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid input data: "+err.Error())
		return
	}

	prompt := &model.Prompt{
		Content:   req.Content,
		Title:     req.Title,
		ModelName: req.ModelName,
		Score:     *req.Score,
	}

	if err := service.SavePrompt(prompt); err != nil {
		handleServiceError(c, err)
		return
	}

	Success(c, gin.H{
		"id": prompt.ID,
	})
}

func GetPromptHandler(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		Error(c, http.StatusBadRequest, "Invalid prompt ID")
		return
	}

	prompt, err := service.GetPromptByID(id)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	Success(c, prompt)
}

func DeletePromptHandler(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		Error(c, http.StatusBadRequest, "Invalid prompt ID")
		return
	}

	if err := service.DeletePrompt(id); err != nil {
		handleServiceError(c, err)
		return
	}

	Success(c, nil)
}

func UpdatePromptHandler(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		Error(c, http.StatusBadRequest, "Invalid prompt ID")
		return
	}

	var req struct {
		Content   *string  `json:"content"`
		Title     *string  `json:"title"`
		ModelName *string  `json:"model_name"`
		Score     *float64 `json:"score"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid input data")
		return
	}

	err = service.UpdatePrompt(id, service.UpdatePromptInput{
		Content:   req.Content,
		Title:     req.Title,
		ModelName: req.ModelName,
		Score:     req.Score,
	})

	if err != nil {
		handleServiceError(c, err)
		return
	}

	Success(c, nil)
}

func ListPromptsHandler(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page <= 0 {
		Error(c, http.StatusBadRequest, "Invalid page number")
		return
	}

	pageSize, err := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	if err != nil || pageSize <= 0 {
		Error(c, http.StatusBadRequest, "Invalid page size")
		return
	}

	if pageSize > 100 {
		pageSize = 100
	}

	prompts, total, err := service.GetPrompts(page, pageSize)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	Success(c, gin.H{
		"items":     prompts,
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}
