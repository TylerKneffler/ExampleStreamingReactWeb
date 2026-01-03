package admin

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
)

func DashboardHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	
	if r.Method == http.MethodOptions {
		return
	}
	
	// Try different possible paths for the dashboard HTML file
	possiblePaths := []string{
		filepath.Join("admin", "pages", "dashboard.html"),
		"admin/pages/dashboard.html",
		"./admin/pages/dashboard.html",
	}
	
	var dashboardPath string
	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			dashboardPath = path
			break
		}
	}
	
	if dashboardPath == "" {
		http.Error(w, "Dashboard file not found", http.StatusNotFound)
		fmt.Printf("Dashboard file not found. Checked paths: %v\n", possiblePaths)
		return
	}
	
	http.ServeFile(w, r, dashboardPath)
}

func AdminHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		return
	}
	fmt.Fprintln(w, `{"message": "Admin endpoint"}`)
}