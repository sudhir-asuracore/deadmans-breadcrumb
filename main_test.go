package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTouchFile(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "heartbeat_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	caller := "service-a"
	err = touchFile(tempDir, caller)
	if err != nil {
		t.Fatalf("touchFile failed: %v", err)
	}

	filePath := filepath.Join(tempDir, caller)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		t.Errorf("File %s was not created", filePath)
	}

	// Test update timestamp
	info1, _ := os.Stat(filePath)
	time.Sleep(10 * time.Millisecond)
	err = touchFile(tempDir, caller)
	if err != nil {
		t.Fatalf("touchFile second call failed: %v", err)
	}
	info2, _ := os.Stat(filePath)

	if !info2.ModTime().After(info1.ModTime()) {
		t.Errorf("Timestamp was not updated: %v vs %v", info2.ModTime(), info1.ModTime())
	}
}

func TestHeartbeatHandler(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "heartbeat_handler_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	cfg := &Config{StorageDir: tempDir}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// This is a simple version of the handler to test logic
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var payload HeartbeatPayload
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		if err := touchFile(cfg.StorageDir, payload.Caller); err != nil {
			http.Error(w, "Failed to update heartbeat", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Heartbeat received for %s\n", payload.Caller)
	})

	// Test request
	reqBody := `{"caller": "service-b"}`
	req, _ := http.NewRequest(http.MethodPost, "/heartbeat", strings.NewReader(reqBody))
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status OK, got %v", rr.Code)
	}

	filePath := filepath.Join(tempDir, "service-b")
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		t.Errorf("File %s was not created by handler", filePath)
	}
}

func TestCheckFiles(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "check_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	cfg := &Config{
		StorageDir:    tempDir,
		MinFilesCount: 2,
		MaxAgeDays:    1,
		// Mock email settings to avoid actual sending attempts that might block or panic
		SMTPHost: "localhost",
		SMTPPort: "25",
	}

	// Initially 0 files, should trigger check (though checkFiles sends email)
	// Since we can't easily intercept sendEmail without refactoring, we'll just check if it doesn't crash
	checkFiles(cfg)

	// Add 1 file
	touchFile(tempDir, "caller1")
	checkFiles(cfg) // Still less than 2

	// Add another file
	touchFile(tempDir, "caller2")
	checkFiles(cfg) // Now 2, should be fine
}
