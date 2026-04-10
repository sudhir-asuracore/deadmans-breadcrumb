package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/smtp"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

var (
	Version = "dev"
)

type Config struct {
	HeartbeatPort        string
	StorageDir           string
	CheckIntervalSeconds int
	MinFilesCount        int
	MaxAgeDays           int
	SMTPHost             string
	SMTPPort             string
	SMTPUser             string
	SMTPPass             string
	EmailFrom            string
	EmailTo              string
	EmailSubject         string
	EmailBody            string
}

func loadConfig(envPath string) (*Config, error) {
	if envPath != "" {
		err := godotenv.Load(envPath)
		if err != nil {
			log.Printf("Error loading specified .env file %s: %v\n", envPath, err)
		}
	} else {
		err := godotenv.Load()
		if err != nil {
			log.Println("No default .env file found or error loading it")
		}
	}

	getEnv := func(key, fallback string) string {
		if value, ok := os.LookupEnv(key); ok {
			return value
		}
		return fallback
	}

	getEnvInt := func(key string, fallback int) int {
		if value, ok := os.LookupEnv(key); ok {
			i, err := strconv.Atoi(value)
			if err == nil {
				return i
			}
		}
		return fallback
	}

	return &Config{
		HeartbeatPort:        getEnv("HEARTBEAT_PORT", "8080"),
		StorageDir:           getEnv("STORAGE_DIR", "./heartbeats"),
		CheckIntervalSeconds: getEnvInt("CHECK_INTERVAL_SECONDS", 3600),
		MinFilesCount:        getEnvInt("MIN_FILES_COUNT", 1),
		MaxAgeDays:           getEnvInt("MAX_AGE_DAYS", 1),
		SMTPHost:             getEnv("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:             getEnv("SMTP_PORT", "587"),
		SMTPUser:             getEnv("SMTP_USER", ""),
		SMTPPass:             getEnv("SMTP_PASS", ""),
		EmailFrom:            getEnv("EMAIL_FROM", ""),
		EmailTo:              getEnv("EMAIL_TO", ""),
		EmailSubject:         getEnv("EMAIL_SUBJECT", "Heartbeat Alert"),
		EmailBody:            getEnv("EMAIL_BODY", "Warning: The minimum number of updated files has not been reached."),
	}, nil
}

type HeartbeatPayload struct {
	Caller string `json:"caller"`
}

func touchFile(dir, caller string) error {
	if caller == "" {
		return fmt.Errorf("caller name cannot be empty")
	}

	// Simple sanitization to prevent path traversal
	caller = filepath.Base(caller)
	if caller == "." || caller == "/" || caller == ".." {
		return fmt.Errorf("invalid caller name")
	}

	// Ensure directory exists
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	filePath := filepath.Join(dir, caller)

	// Create or update the file
	f, err := os.OpenFile(filePath, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	f.Close()

	// Update the timestamp
	now := time.Now()
	if err := os.Chtimes(filePath, now, now); err != nil {
		return err
	}

	return nil
}

func sendEmail(cfg *Config) error {
	auth := smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPHost)
	msg := []byte(fmt.Sprintf("To: %s\r\n"+
		"Subject: %s\r\n"+
		"\r\n"+
		"%s\r\n", cfg.EmailTo, cfg.EmailSubject, cfg.EmailBody))

	addr := fmt.Sprintf("%s:%s", cfg.SMTPHost, cfg.SMTPPort)
	return smtp.SendMail(addr, auth, cfg.EmailFrom, []string{cfg.EmailTo}, msg)
}

func checkFiles(cfg *Config) {
	files, err := os.ReadDir(cfg.StorageDir)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("Storage directory %s does not exist yet\n", cfg.StorageDir)
		} else {
			log.Printf("Error reading storage directory: %v\n", err)
		}
		// If directory doesn't exist, we definitely have 0 updated files
		if cfg.MinFilesCount > 0 {
			log.Println("Not enough updated files, sending alert...")
			if err := sendEmail(cfg); err != nil {
				log.Printf("Failed to send email: %v\n", err)
			}
		}
		return
	}

	count := 0
	threshold := time.Now().AddDate(0, 0, -cfg.MaxAgeDays)

	for _, file := range files {
		info, err := file.Info()
		if err != nil {
			continue
		}
		if info.ModTime().After(threshold) {
			count++
		}
	}

	log.Printf("Found %d files updated in the last %d days. Required: %d\n", count, cfg.MaxAgeDays, cfg.MinFilesCount)

	if count < cfg.MinFilesCount {
		log.Println("Not enough updated files, sending alert...")
		if err := sendEmail(cfg); err != nil {
			log.Printf("Failed to send email: %v\n", err)
		}
	}
}

func main() {
	var (
		envPath     string
		showVersion bool
	)

	flag.StringVar(&envPath, "config", "", "Path to .env configuration file")
	flag.BoolVar(&showVersion, "version", false, "Show version and exit")
	flag.Parse()

	if showVersion {
		fmt.Printf("Dead Man's Breadcrumb version: %s\n", Version)
		return
	}

	cfg, err := loadConfig(envPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Create storage directory if it doesn't exist
	if err := os.MkdirAll(cfg.StorageDir, 0755); err != nil {
		log.Fatalf("Failed to create storage directory: %v", err)
	}

	// Scheduler
	go func() {
		// Initial check
		checkFiles(cfg)

		ticker := time.NewTicker(time.Duration(cfg.CheckIntervalSeconds) * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			checkFiles(cfg)
		}
	}()

	// Heartbeat HTTP Server
	http.HandleFunc("/heartbeat", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Failed to read body", http.StatusBadRequest)
			return
		}

		var payload HeartbeatPayload
		if err := json.Unmarshal(body, &payload); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		if err := touchFile(cfg.StorageDir, payload.Caller); err != nil {
			log.Printf("Error touching file for caller %s: %v\n", payload.Caller, err)
			http.Error(w, "Failed to update heartbeat", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Heartbeat received for %s\n", payload.Caller)
	})

	log.Printf("Heartbeat service starting on port %s...\n", cfg.HeartbeatPort)
	if err := http.ListenAndServe(":"+cfg.HeartbeatPort, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
