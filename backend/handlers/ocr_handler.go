package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"path/filepath"

	"biodata-ocr/backend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type OCRHandler struct {
	OCRServiceURL string
}

func NewOCRHandler() *OCRHandler {
	url := os.Getenv("OCR_SERVICE_URL")
	if url == "" {
		url = "http://localhost:5000"
	}
	return &OCRHandler{OCRServiceURL: url}
}

// ScanKTP handles POST /api/ocr/scan
func (h *OCRHandler) ScanKTP(c *gin.Context) {
	// Get uploaded file
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: "File upload is required. Use 'file' field.",
		})
		return
	}
	defer file.Close()

	// Create upload directory
	uploadDir := "/tmp/uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: "Failed to create upload directory",
		})
		return
	}

	// Save file with UUID name
	ext := filepath.Ext(header.Filename)
	filename := uuid.New().String() + ext
	savePath := filepath.Join(uploadDir, filename)

	out, err := os.Create(savePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: "Failed to save uploaded file",
		})
		return
	}
	defer out.Close()

	if _, err := io.Copy(out, file); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: "Failed to write uploaded file",
		})
		return
	}

	// Re-open saved file to forward to OCR service
	savedFile, err := os.Open(savePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: "Failed to read saved file",
		})
		return
	}
	defer savedFile.Close()

	// Forward file to OCR service via multipart POST
	var requestBody bytes.Buffer
	writer := multipart.NewWriter(&requestBody)

	// Use CreatePart instead of CreateFormFile to preserve the original
	// content-type. CreateFormFile hardcodes "application/octet-stream",
	// which the OCR service rejects with 400.
	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	partHeader := make(textproto.MIMEHeader)
	partHeader.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, filename))
	partHeader.Set("Content-Type", contentType)

	part, err := writer.CreatePart(partHeader)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: "Failed to create multipart request",
		})
		return
	}

	if _, err := io.Copy(part, savedFile); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: "Failed to prepare file for OCR service",
		})
		return
	}
	writer.Close()

	ocrURL := fmt.Sprintf("%s/ocr/scan", h.OCRServiceURL)
	log.Printf("[OCR Handler] Attempting to connect to OCR service at: %s", ocrURL)
	req, err := http.NewRequest("POST", ocrURL, &requestBody)
	if err != nil {
		log.Printf("[OCR Handler] Failed to create OCR request: %v", err)
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: "Failed to create OCR request",
		})
		return
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[OCR Handler] Failed to connect to OCR service: %v", err)
		c.JSON(http.StatusBadGateway, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: "Failed to connect to OCR service: " + err.Error(),
		})
		return
	}
	defer resp.Body.Close()
	log.Printf("[OCR Handler] OCR service responded with status: %d", resp.StatusCode)

	// Read OCR response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: "Failed to read OCR service response",
		})
		return
	}

	if resp.StatusCode != http.StatusOK {
		c.JSON(http.StatusBadGateway, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: fmt.Sprintf("OCR service returned error (status %d)", resp.StatusCode),
		})
		return
	}

	// Parse OCR response
	var ocrResult map[string]interface{}
	if err := json.Unmarshal(body, &ocrResult); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Data:    nil,
			Message: "Failed to parse OCR service response",
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    ocrResult,
		Message: "KTP scanned successfully",
	})
}
