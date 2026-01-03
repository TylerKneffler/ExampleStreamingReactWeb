package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type VideoInfo struct {
	Name string    `json:"name"`
	Size int64     `json:"size"`
	UploadTime time.Time `json:"uploadTime"`
	Path string    `json:"path"`
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	
	if r.Method == http.MethodOptions {
		return
	}
	
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// Parse multipart form
	err := r.ParseMultipartForm(100 << 20) // 100 MB max
	if err != nil {
		http.Error(w, "Unable to parse form", http.StatusBadRequest)
		return
	}
	
	file, header, err := r.FormFile("video")
	if err != nil {
		http.Error(w, "Unable to get file", http.StatusBadRequest)
		return
	}
	defer file.Close()
	
	// Validate file type
	filename := header.Filename
	if !isVideoFile(filename) {
		http.Error(w, "Only video files are allowed", http.StatusBadRequest)
		return
	}
	
	// Create uploads directory if it doesn't exist
	uploadsDir := "uploads"
	if err := os.MkdirAll(uploadsDir, 0755); err != nil {
		http.Error(w, "Unable to create uploads directory", http.StatusInternalServerError)
		return
	}
	
	// Create unique filename
	timestamp := time.Now().Format("20060102_150405")
	filename = fmt.Sprintf("%s_%s", timestamp, filename)
	filePath := filepath.Join(uploadsDir, filename)
	
	// Create destination file
	destFile, err := os.Create(filePath)
	if err != nil {
		http.Error(w, "Unable to create file", http.StatusInternalServerError)
		return
	}
	defer destFile.Close()
	
	// Copy file content
	_, err = io.Copy(destFile, file)
	if err != nil {
		http.Error(w, "Unable to save file", http.StatusInternalServerError)
		return
	}
	
	response := VideoInfo{
		Name:       filename,
		Size:       header.Size,
		UploadTime: time.Now(),
		Path:       filePath,
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Video uploaded successfully",
		"video":   response,
	})
}

func ListVideosHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	
	if r.Method == http.MethodOptions {
		return
	}
	
	uploadsDir := "uploads"
	files, err := os.ReadDir(uploadsDir)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"videos":  []VideoInfo{},
		})
		return
	}
	
	var videos []VideoInfo
	for _, file := range files {
		if !file.IsDir() && isVideoFile(file.Name()) {
			filePath := filepath.Join(uploadsDir, file.Name())
			fileInfo, err := file.Info()
			if err != nil {
				continue
			}
			
			video := VideoInfo{
				Name:       file.Name(),
				Size:       fileInfo.Size(),
				UploadTime: fileInfo.ModTime(),
				Path:       filePath,
			}
			videos = append(videos, video)
		}
	}
	
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"videos":  videos,
	})
}

func isVideoFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	videoExts := []string{".mp4", ".avi", ".mov", ".wmv", ".flv", ".webm", ".mkv"}
	for _, validExt := range videoExts {
		if ext == validExt {
			return true
		}
	}
	return false
}