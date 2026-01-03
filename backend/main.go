package main

import (
	"fmt"
	"net/http"
	"github.com/GoProject/backend/admin"
	"github.com/GoProject/backend/handlers"
)

func main() {
	// Serve static files (must be before root route)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("admin/"))))
	
	// Serve uploaded videos (must be before root route)
	http.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads/"))))
	
	// API routes
	http.HandleFunc("/api/admin", admin.AdminHandler)
	http.HandleFunc("/api/upload", handlers.UploadHandler)
	http.HandleFunc("/api/videos", handlers.ListVideosHandler)
	
	// Streaming routes
	http.HandleFunc("/stream", handlers.StreamHandler)
	http.HandleFunc("/stream/", handlers.StreamHandler)
	http.HandleFunc("/hls", handlers.HLSHandler)
	http.HandleFunc("/webrtc", handlers.WebRTCHandler)
	
	// Admin routes (keeping for backward compatibility)
	http.HandleFunc("/admin", admin.DashboardHandler)
	http.HandleFunc("/admin/", admin.DashboardHandler)
	
	// Root route - serve dashboard (must be last)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		admin.DashboardHandler(w, r)
	})
	
	fmt.Println("Server is running on port 8080")
	fmt.Println("Admin dashboard available at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}