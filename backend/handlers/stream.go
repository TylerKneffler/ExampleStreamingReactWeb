package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// StreamHandler handles video streaming with HTTP Range requests
func StreamHandler(w http.ResponseWriter, r *http.Request) {
	// Enable CORS
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Range")
	w.Header().Set("Access-Control-Expose-Headers", "Content-Range, Accept-Ranges, Content-Length")
	
	if r.Method == http.MethodOptions {
		return
	}

	// Get video filename from URL path or query parameter
	videoPath := r.URL.Query().Get("video")
	if videoPath == "" {
		// Extract from URL path: /stream/video.mp4
		pathParts := strings.Split(r.URL.Path, "/")
		if len(pathParts) > 2 {
			videoPath = pathParts[len(pathParts)-1]
		}
	}

	if videoPath == "" {
		http.Error(w, "Video path not specified", http.StatusBadRequest)
		return
	}

	// Construct full file path
	fullPath := filepath.Join("uploads", videoPath)
	
	// Check if file exists
	fileInfo, err := os.Stat(fullPath)
	if err != nil {
		http.Error(w, "Video not found", http.StatusNotFound)
		return
	}

	// Open the video file
	file, err := os.Open(fullPath)
	if err != nil {
		http.Error(w, "Cannot open video file", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Set content type based on file extension
	contentType := getVideoContentType(videoPath)
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Accept-Ranges", "bytes")

	fileSize := fileInfo.Size()
	
	// Handle Range requests for video seeking/progressive download
	rangeHeader := r.Header.Get("Range")
	if rangeHeader != "" {
		handleRangeRequest(w, r, file, fileSize, rangeHeader)
	} else {
		// Serve entire file
		w.Header().Set("Content-Length", strconv.FormatInt(fileSize, 10))
		w.WriteHeader(http.StatusOK)
		io.Copy(w, file)
	}
}

// HLSHandler serves HLS manifest and segments
func HLSHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	
	if r.Method == http.MethodOptions {
		return
	}

	videoPath := r.URL.Query().Get("video")
	if videoPath == "" {
		http.Error(w, "Video path not specified", http.StatusBadRequest)
		return
	}

	// For now, redirect to regular stream - in production you'd generate HLS segments
	// This is where you'd integrate with FFmpeg to create .m3u8 playlists and .ts segments
	http.Redirect(w, r, fmt.Sprintf("/stream?video=%s", videoPath), http.StatusTemporaryRedirect)
}

// WebRTCHandler for real-time streaming (placeholder)
func WebRTCHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	
	if r.Method == http.MethodOptions {
		return
	}

	// WebRTC implementation would go here
	// This requires a signaling server and STUN/TURN servers
	fmt.Fprintln(w, `{"message": "WebRTC streaming endpoint - not implemented yet"}`)
}

func handleRangeRequest(w http.ResponseWriter, r *http.Request, file *os.File, fileSize int64, rangeHeader string) {
	// Parse range header: "bytes=start-end"
	ranges := strings.TrimPrefix(rangeHeader, "bytes=")
	rangeParts := strings.Split(ranges, "-")
	
	var start, end int64
	var err error
	
	if rangeParts[0] != "" {
		start, err = strconv.ParseInt(rangeParts[0], 10, 64)
		if err != nil {
			http.Error(w, "Invalid range", http.StatusRequestedRangeNotSatisfiable)
			return
		}
	}
	
	if len(rangeParts) > 1 && rangeParts[1] != "" {
		end, err = strconv.ParseInt(rangeParts[1], 10, 64)
		if err != nil {
			end = fileSize - 1
		}
	} else {
		end = fileSize - 1
	}
	
	// Validate range
	if start < 0 || end >= fileSize || start > end {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", fileSize))
		http.Error(w, "Requested range not satisfiable", http.StatusRequestedRangeNotSatisfiable)
		return
	}
	
	contentLength := end - start + 1
	
	// Set response headers
	w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, fileSize))
	w.Header().Set("Content-Length", strconv.FormatInt(contentLength, 10))
	w.WriteHeader(http.StatusPartialContent)
	
	// Seek to start position
	file.Seek(start, 0)
	
	// Copy the requested range
	io.CopyN(w, file, contentLength)
}

func getVideoContentType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".mp4":
		return "video/mp4"
	case ".webm":
		return "video/webm"
	case ".ogg":
		return "video/ogg"
	case ".avi":
		return "video/x-msvideo"
	case ".mov":
		return "video/quicktime"
	case ".wmv":
		return "video/x-ms-wmv"
	case ".flv":
		return "video/x-flv"
	case ".mkv":
		return "video/x-matroska"
	default:
		return "video/mp4" // Default fallback
	}
}