package httpapi

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tumit/newsstand/apps/api/internal/api"
	"github.com/tumit/newsstand/apps/api/internal/storage"
)

const (
	maxImageBytes        = 10 * 1024 * 1024 // 10 MB; news-site friendly, adjustable
	maxMultipartOverhead = 1 << 20          // room for multipart headers and boundaries
)

// UploadImage accepts a multipart image file, stores it in object storage,
// and returns a delivery URL (POST /api/v1/me/images).
func (h *Handler) UploadImage(c *gin.Context) {
	userID, ok := h.requireUser(c)
	if !ok {
		return
	}
	if !h.gateRateLimit(c, h.uploadLimiter) {
		return
	}
	if h.storage == nil || !h.storage.Configured() {
		writeError(c, http.StatusServiceUnavailable, "storage_unavailable", "image storage is not configured")
		return
	}

	// Cap the request body before multipart parsing so an oversized upload
	// cannot be read into memory or temporary files.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxImageBytes+maxMultipartOverhead)

	fileHeader, err := c.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(c, http.StatusBadRequest, "file_too_large", fmt.Sprintf("image must be at most %d bytes", maxImageBytes))
			return
		}
		writeError(c, http.StatusBadRequest, "invalid_request", "expected a multipart file field named file")
		return
	}
	if fileHeader.Size > maxImageBytes {
		writeError(c, http.StatusBadRequest, "file_too_large", fmt.Sprintf("image must be at most %d bytes", maxImageBytes))
		return
	}

	src, err := fileHeader.Open()
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_file", "could not read the uploaded file")
		return
	}
	defer src.Close()

	// Read the whole file into memory (max 10 MB) so the S3 client can send
	// a known Content-Length instead of chunked transfer encoding, which
	// Neon Object Storage does not support.
	data, err := io.ReadAll(src)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_file", "could not read the uploaded file")
		return
	}

	// Sniff content type from the first 512 bytes rather than trusting the
	// client-supplied header.
	sniffLen := len(data)
	if sniffLen > 512 {
		sniffLen = 512
	}
	contentType := http.DetectContentType(data[:sniffLen])
	ext := storage.SafeExt(contentType)
	if ext == "" {
		writeError(c, http.StatusBadRequest, "invalid_type", "only jpeg, png, webp, or gif images are allowed")
		return
	}

	reader := bytes.NewReader(data)

	key := fmt.Sprintf("posts/%d/%s%s", userID, newUUID(), ext)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	url, err := h.storage.Upload(ctx, key, contentType, reader)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "upload_failed", "could not store the image")
		return
	}
	c.JSON(http.StatusOK, api.UploadImageResponse{Url: url})
}

func newUUID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// Fall back to time-based uniqueness; extremely unlikely.
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return hex.EncodeToString(b)
}
