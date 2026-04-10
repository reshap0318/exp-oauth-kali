package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/reshap0318/go-boilerplate/internal/dtos"
	"github.com/reshap0318/go-boilerplate/internal/helpers"
	"github.com/reshap0318/go-boilerplate/internal/repositories"
)

// ApplicationCreate handles POST /api/applications
func (h *Handlers) ApplicationCreate(c *gin.Context) {
	var req dtos.ApplicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(c, err.Error())
		return
	}

	dto, err := h.svcs.ApplicationCreate(c.Request.Context(), req)
	if err != nil {
		helpers.InternalServerError(c, "Failed to create application")
		return
	}

	helpers.Created(c, "Application created successfully", dto)
}

// ApplicationGetAll handles GET /api/applications with pagination
func (h *Handlers) ApplicationGetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	opts := &repositories.QueryOptions{
		Page:     page,
		PageSize: pageSize,
	}

	result, err := h.svcs.ApplicationGetAll(c.Request.Context(), opts)
	if err != nil {
		helpers.InternalServerError(c, "Failed to fetch applications")
		return
	}

	// Convert to DTO list for response
	appDTOs := make([]dtos.ApplicationDTO, len(result.Data))
	for i, a := range result.Data {
		appDTOs[i] = dtos.ToApplicationDTO(&a)
	}

	helpers.OK(c, "Applications fetched successfully", gin.H{
		"data":        appDTOs,
		"total":       result.Total,
		"page":        result.Page,
		"page_size":   result.PageSize,
		"total_pages": result.TotalPages,
	})
}

// ApplicationGetByID handles GET /api/applications/:id
func (h *Handlers) ApplicationGetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		helpers.BadRequest(c, "Invalid application ID")
		return
	}

	dto, err := h.svcs.ApplicationGetByID(c.Request.Context(), uint(id))
	if err != nil {
		helpers.NotFound(c, "Application not found")
		return
	}

	helpers.OK(c, "Application fetched successfully", dto)
}

// ApplicationUpdate handles PUT /api/applications/:id
func (h *Handlers) ApplicationUpdate(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		helpers.BadRequest(c, "Invalid application ID")
		return
	}

	var req dtos.ApplicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(c, err.Error())
		return
	}

	dto, err := h.svcs.ApplicationUpdate(c.Request.Context(), uint(id), req)
	if err != nil {
		helpers.NotFound(c, "Application not found")
		return
	}

	helpers.OK(c, "Application updated successfully", dto)
}

// ApplicationDelete handles DELETE /api/applications/:id
func (h *Handlers) ApplicationDelete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		helpers.BadRequest(c, "Invalid application ID")
		return
	}

	err = h.svcs.ApplicationDelete(c.Request.Context(), uint(id))
	if err != nil {
		helpers.NotFound(c, "Application not found")
		return
	}

	helpers.OK(c, "Application deleted successfully", nil)
}
