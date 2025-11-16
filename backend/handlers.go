package main

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

var nasRoot = os.Getenv("NAS_ROOT")

type FileInfo struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	Size      int64  `json:"size"`
	IsDir     bool   `json:"isDir"`
	ModTime   string `json:"modTime"`
	Extension string `json:"extension"`
}

// listFiles - 디렉토리 파일 목록 조회
func listFiles(c *gin.Context) {
	path := c.Query("path")
	if path == "" {
		path = "/"
	}

	fullPath := filepath.Join(nasRoot, path)

	// 보안 검증: 경로 탐색 공격 방지
	if !strings.HasPrefix(filepath.Clean(fullPath), nasRoot) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid path"})
		return
	}

	entries, err := os.ReadDir(fullPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var files []FileInfo
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}

		ext := ""
		if !entry.IsDir() {
			ext = strings.TrimPrefix(filepath.Ext(entry.Name()), ".")
		}

		files = append(files, FileInfo{
			Name:      entry.Name(),
			Path:      filepath.Join(path, entry.Name()),
			Size:      info.Size(),
			IsDir:     entry.IsDir(),
			ModTime:   info.ModTime().Format("2006-01-02 15:04:05"),
			Extension: ext,
		})
	}

	c.JSON(http.StatusOK, gin.H{"files": files, "currentPath": path})
}

// downloadFile - 파일 다운로드
func downloadFile(c *gin.Context) {
	path := c.Query("path")
	if path == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Path is required"})
		return
	}

	fullPath := filepath.Join(nasRoot, path)

	// 보안 검증
	if !strings.HasPrefix(filepath.Clean(fullPath), nasRoot) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid path"})
		return
	}

	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}

	c.File(fullPath)
}

// uploadFile - 파일 업로드
func uploadFile(c *gin.Context) {
	path := c.PostForm("path")
	if path == "" {
		path = "/"
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}

	fullPath := filepath.Join(nasRoot, path, file.Filename)

	// 보안 검증
	if !strings.HasPrefix(filepath.Clean(fullPath), nasRoot) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid path"})
		return
	}

	if err := c.SaveUploadedFile(file, fullPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "File uploaded successfully"})
}

// deleteFile - 파일/디렉토리 삭제
func deleteFile(c *gin.Context) {
	path := c.Query("path")
	if path == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Path is required"})
		return
	}

	fullPath := filepath.Join(nasRoot, path)

	// 보안 검증
	if !strings.HasPrefix(filepath.Clean(fullPath), nasRoot) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid path"})
		return
	}

	if err := os.RemoveAll(fullPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Deleted successfully"})
}

// moveFile - 파일/디렉토리 이동
func moveFile(c *gin.Context) {
	var req struct {
		Source      string `json:"source"`
		Destination string `json:"destination"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sourcePath := filepath.Join(nasRoot, req.Source)
	destPath := filepath.Join(nasRoot, req.Destination)

	// 보안 검증
	if !strings.HasPrefix(filepath.Clean(sourcePath), nasRoot) ||
		!strings.HasPrefix(filepath.Clean(destPath), nasRoot) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid path"})
		return
	}

	if err := os.Rename(sourcePath, destPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Moved successfully"})
}

// copyFile - 파일/디렉토리 복사
func copyFile(c *gin.Context) {
	var req struct {
		Source      string `json:"source"`
		Destination string `json:"destination"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sourcePath := filepath.Join(nasRoot, req.Source)
	destPath := filepath.Join(nasRoot, req.Destination)

	// 보안 검증
	if !strings.HasPrefix(filepath.Clean(sourcePath), nasRoot) ||
		!strings.HasPrefix(filepath.Clean(destPath), nasRoot) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid path"})
		return
	}

	if err := copyFileOrDir(sourcePath, destPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Copied successfully"})
}

// renameFile - 파일/디렉토리 이름 변경
func renameFile(c *gin.Context) {
	var req struct {
		Path    string `json:"path"`
		NewName string `json:"newName"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	oldPath := filepath.Join(nasRoot, req.Path)
	newPath := filepath.Join(filepath.Dir(oldPath), req.NewName)

	// 보안 검증
	if !strings.HasPrefix(filepath.Clean(oldPath), nasRoot) ||
		!strings.HasPrefix(filepath.Clean(newPath), nasRoot) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid path"})
		return
	}

	if err := os.Rename(oldPath, newPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Renamed successfully"})
}

// createDirectory - 새 디렉토리 생성
func createDirectory(c *gin.Context) {
	var req struct {
		Path string `json:"path"`
		Name string `json:"name"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fullPath := filepath.Join(nasRoot, req.Path, req.Name)

	// 보안 검증
	if !strings.HasPrefix(filepath.Clean(fullPath), nasRoot) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid path"})
		return
	}

	if err := os.MkdirAll(fullPath, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Directory created successfully"})
}

// Helper function: 파일/디렉토리 복사
func copyFileOrDir(src, dst string) error {
	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}

	if srcInfo.IsDir() {
		return copyDir(src, dst)
	}
	return copyFileContent(src, dst)
}

func copyFileContent(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

func copyDir(src, dst string) error {
	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dst, srcInfo.Mode()); err != nil {
		return err
	}

	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			if err := copyDir(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			if err := copyFileContent(srcPath, dstPath); err != nil {
				return err
			}
		}
	}

	return nil
}
