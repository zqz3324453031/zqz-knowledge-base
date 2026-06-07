package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"rag-server/models"
	"rag-server/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// DocumentHandler handles document upload and management
type DocumentHandler struct {
	ragService *services.RAGService
	uploadDir  string
}

func NewDocumentHandler(rag *services.RAGService, uploadDir string) *DocumentHandler {
	return &DocumentHandler{
		ragService: rag,
		uploadDir:  uploadDir,
	}
}

// Upload handles file upload, parsing, embedding, and storage
func (h *DocumentHandler) Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "no_file",
			Message: "请上传一个文件",
		})
		return
	}

	// Save uploaded file temporarily
	tmpName := uuid.New().String() + filepath.Ext(file.Filename)
	tmpPath := filepath.Join(h.uploadDir, tmpName)

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "open_error",
			Message: "无法打开上传文件",
		})
		return
	}
	defer src.Close()

	dst, err := os.Create(tmpPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "create_error",
			Message: "无法保存文件",
		})
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		os.Remove(tmpPath)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "write_error",
			Message: "文件保存失败",
		})
		return
	}
	defer os.Remove(tmpPath) // clean up temp file after processing

	// Process the document (parse, embed, store)
	doc, err := h.ragService.ProcessDocument(tmpPath, file.Filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "process_error",
			Message: "文档处理失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.UploadResponse{
		Document: models.Document{
			ID:        doc.ID,
			Filename:  doc.Filename,
			Size:      doc.Size,
			Chunks:    len(doc.Chunks),
		},
		Message: "文档上传成功，已生成 " + formatChunkCount(len(doc.Chunks)) + " 个知识片段",
	})
}

// List returns all stored documents
func (h *DocumentHandler) List(c *gin.Context) {
	docs := h.ragService.GetDocuments()
	chunks, docCount := h.ragService.GetStats()

	c.JSON(http.StatusOK, gin.H{
		"documents":   docs,
		"total_docs":  docCount,
		"total_chunks": chunks,
	})
}

// Delete removes a document and its chunks
func (h *DocumentHandler) Delete(c *gin.Context) {
	docID := c.Param("id")
	if docID == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "missing_id",
			Message: "请提供文档ID",
		})
		return
	}

	if err := h.ragService.DeleteDocument(docID); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "delete_error",
			Message: "删除失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "文档已删除"})
}

func formatChunkCount(n int) string {
	return fmt.Sprintf("%d", n)
}
