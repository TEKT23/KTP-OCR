package handlers

import (
	"math"
	"net/http"
	"strconv"

	"biodata-ocr/backend/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BiodataHandler struct {
	DB *gorm.DB
}

func NewBiodataHandler(db *gorm.DB) *BiodataHandler {
	return &BiodataHandler{DB: db}
}

// ListBiodata handles GET /api/biodata with pagination
func (h *BiodataHandler) ListBiodata(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	var biodatas []models.Biodata
	var total int64

	h.DB.Model(&models.Biodata{}).Count(&total)
	result := h.DB.Order("created_at DESC").Offset(offset).Limit(limit).Find(&biodatas)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: "Failed to fetch biodata list",
		})
		return
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data: models.PaginatedResponse{
			Items:      biodatas,
			Total:      total,
			Page:       page,
			Limit:      limit,
			TotalPages: totalPages,
		},
		Message: "Biodata list retrieved successfully",
	})
}

// CreateBiodata handles POST /api/biodata
func (h *BiodataHandler) CreateBiodata(c *gin.Context) {
	var biodata models.Biodata

	if err := c.ShouldBindJSON(&biodata); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: "Invalid request body: " + err.Error(),
		})
		return
	}

	// Validate required fields
	if biodata.Nama == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: "Nama is required",
		})
		return
	}

	if biodata.Salutation == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: "Salutation is required",
		})
		return
	}

	if biodata.Posisi == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: "Posisi is required",
		})
		return
	}

	result := h.DB.Create(&biodata)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: "Failed to save biodata: " + result.Error.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, models.APIResponse{
		Success: true,
		Data:    biodata,
		Message: "Biodata saved successfully",
	})
}

// GetBiodata handles GET /api/biodata/:id
func (h *BiodataHandler) GetBiodata(c *gin.Context) {
	id := c.Param("id")

	var biodata models.Biodata
	result := h.DB.First(&biodata, id)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.APIResponse{
				Success: false,
				Data:    nil,
				Message: "Biodata not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: "Failed to fetch biodata",
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    biodata,
		Message: "Biodata retrieved successfully",
	})
}

// UpdateBiodata handles PUT /api/biodata/:id
func (h *BiodataHandler) UpdateBiodata(c *gin.Context) {
	id := c.Param("id")

	var biodata models.Biodata
	if err := h.DB.First(&biodata, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.APIResponse{
				Success: false,
				Data:    nil,
				Message: "Biodata not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: "Failed to fetch biodata",
		})
		return
	}

	var input models.Biodata
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: "Invalid request body: " + err.Error(),
		})
		return
	}

	// Update fields
	h.DB.Model(&biodata).Updates(models.Biodata{
		Salutation:   input.Salutation,
		Nama:         input.Nama,
		TempatLahir:  input.TempatLahir,
		TanggalLahir: input.TanggalLahir,
		NIK:          input.NIK,
		Alamat:       input.Alamat,
		Kecamatan:    input.Kecamatan,
		KotaKab:      input.KotaKab,
		TipeKota:     input.TipeKota,
		Provinsi:     input.Provinsi,
		Posisi:       input.Posisi,
		FotoKTP:      input.FotoKTP,
	})

	// Reload to get updated record
	h.DB.First(&biodata, id)

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    biodata,
		Message: "Biodata updated successfully",
	})
}

// DeleteBiodata handles DELETE /api/biodata/:id
func (h *BiodataHandler) DeleteBiodata(c *gin.Context) {
	id := c.Param("id")

	var biodata models.Biodata
	if err := h.DB.First(&biodata, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.APIResponse{
				Success: false,
				Data:    nil,
				Message: "Biodata not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: "Failed to fetch biodata",
		})
		return
	}

	h.DB.Delete(&biodata)

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    nil,
		Message: "Biodata deleted successfully",
	})
}
