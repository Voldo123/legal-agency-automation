package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPAddr string

	PostgresDSN string

	JWTAccessSecret  string
	JWTRefreshSecret string
	AccessTTL        time.Duration
	RefreshTTL       time.Duration

	CORSAllowedOrigins []string

	StorageRoot string
	BaseURL     string

	RabbitURL        string
	RabbitQueueTasks string
	RabbitQueueRes   string
	RabbitQueueDLQ   string

	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string

	// If true and SMTP fails, create user still succeeds but may expose temp password in API (dev).
	ShowTempPasswordInAPI bool

	BootstrapAdminEmail    string
	BootstrapAdminPassword string
}

func Load() Config {
	loadDotEnvFiles()
	return Config{
		HTTPAddr:          getenv("HTTP_ADDR", ":8080"),
		PostgresDSN:       getenv("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/legal?sslmode=disable"),
		JWTAccessSecret:   must("JWT_ACCESS_SECRET"),
		JWTRefreshSecret:  must("JWT_REFRESH_SECRET"),
		AccessTTL:         mustMinutes("JWT_ACCESS_TTL_MINUTES", 15),
		RefreshTTL:        mustHours("JWT_REFRESH_TTL_HOURS", 24*7),
		CORSAllowedOrigins: splitCSV(getenv("CORS_ALLOWED_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173")),
		StorageRoot:       getenv("STORAGE_ROOT", "./storage"),
		BaseURL:           getenv("BASE_URL", "http://localhost:8080"),
		RabbitURL:         getenv("RABBIT_URL", "amqp://guest:guest@localhost:5672/"),
		RabbitQueueTasks:  getenv("RABBIT_QUEUE_TASKS", "pdf_tasks"),
		RabbitQueueRes:    getenv("RABBIT_QUEUE_RESULTS", "pdf_results"),
		RabbitQueueDLQ:    getenv("RABBIT_QUEUE_DLQ", "pdf_tasks_dlq"),
		SMTPHost:          getenv("SMTP_HOST", ""),
		SMTPPort:          mustInt(getenv("SMTP_PORT", "587"), 587),
		SMTPUser:          getenv("SMTP_USER", ""),
		SMTPPassword:      getenv("SMTP_PASSWORD", ""),
		SMTPFrom:          getenv("SMTP_FROM", "noreply@local"),
		ShowTempPasswordInAPI: getenv("SHOW_TEMP_PASSWORD", "") == "1",
		BootstrapAdminEmail:    getenv("BOOTSTRAP_ADMIN_EMAIL", "admin@local"),
		BootstrapAdminPassword: getenv("BOOTSTRAP_ADMIN_PASSWORD", ""),
	}
}

func getenv(k, def string) string {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	return v
}

func must(k string) string {
	v := os.Getenv(k)
	if v == "" {
		// fail fast: this is a required secret
		panic("missing env: " + k)
	}
	return v
}

func mustMinutes(k string, def int) time.Duration {
	v := getenv(k, "")
	if v == "" {
		return time.Duration(def) * time.Minute
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		panic("invalid int env " + k)
	}
	return time.Duration(i) * time.Minute
}

func mustHours(k string, def int) time.Duration {
	v := getenv(k, "")
	if v == "" {
		return time.Duration(def) * time.Hour
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		panic("invalid int env " + k)
	}
	return time.Duration(i) * time.Hour
}

func mustInt(s string, def int) int {
	if s == "" {
		return def
	}
	i, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return i
}

func splitCSV(s string) []string {
	var out []string
	cur := ""
	for _, r := range s {
		if r == ',' {
			if cur != "" {
				out = append(out, trimSpaces(cur))
			}
			cur = ""
			continue
		}
		cur += string(r)
	}
	if cur != "" {
		out = append(out, trimSpaces(cur))
	}
	var cleaned []string
	for _, v := range out {
		if v != "" {
			cleaned = append(cleaned, v)
		}
	}
	return cleaned
}

// loadDotEnvFiles подхватывает backend/.env при go run из backend/ или из корня репозитория.
// Уже заданные в shell переменные не перезаписываются.
func loadDotEnvFiles() {
	wd, err := os.Getwd()
	if err != nil {
		return
	}
	paths := []string{
		filepath.Join(wd, ".env"),
		filepath.Join(wd, "backend", ".env"),
	}
	if filepath.Base(wd) == "backend" {
		paths = append(paths, filepath.Join(filepath.Dir(wd), "backend", ".env"))
	}
	seen := map[string]struct{}{}
	for _, p := range paths {
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		loadEnvFile(p)
	}
}

func loadEnvFile(path string) {
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		val = strings.Trim(val, `"'`)
		if key == "" || os.Getenv(key) != "" {
			continue
		}
		_ = os.Setenv(key, val)
	}
}

func trimSpaces(s string) string {
	i := 0
	j := len(s)
	for i < j && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	for j > i && (s[j-1] == ' ' || s[j-1] == '\t' || s[j-1] == '\n' || s[j-1] == '\r') {
		j--
	}
	return s[i:j]
}

