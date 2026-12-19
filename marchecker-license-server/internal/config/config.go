package config

import (
	"os"
	"strconv"
	"strings"
)

// Config holds runtime settings for the Marchecker License Server.
type Config struct {
	ListenAddr         string
	DatabaseURL        string
	UseDevMemoryStore  bool
	Ed25519PrivateKey  string
	TLSCertFile        string
	TLSKeyFile         string
	RequireHTTPS       bool
	TrustProxyHeaders  bool
	AdminBootstrapUser string
	AdminBootstrapPass string
	MinAppVersion      string
	OfflineGraceHours  int
	RateLimitPerMin    int
	AdminSessionHours  int
	AllowedOrigins     []string
}

// Load reads configuration from environment variables with safe defaults.
func Load() Config {
	grace := envInt("OFFLINE_GRACE_HOURS", 72)
	if grace < 1 {
		grace = 72
	}
	rate := envInt("RATE_LIMIT_PER_MIN", 30)
	if rate < 5 {
		rate = 30
	}
	sessHours := envInt("ADMIN_SESSION_HOURS", 12)
	if sessHours < 1 {
		sessHours = 12
	}
	originsRaw := os.Getenv("ALLOWED_ORIGINS")
	var origins []string
	if originsRaw != "" {
		for _, o := range strings.Split(originsRaw, ",") {
			if t := strings.TrimSpace(o); t != "" {
				origins = append(origins, t)
			}
		}
	}
	return Config{
		ListenAddr:         envStr("LISTEN_ADDR", ":8443"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		UseDevMemoryStore:  envBool("DEV_MEMORY_STORE", false),
		Ed25519PrivateKey:  os.Getenv("ED25519_PRIVATE_KEY"),
		TLSCertFile:        os.Getenv("TLS_CERT_FILE"),
		TLSKeyFile:         os.Getenv("TLS_KEY_FILE"),
		RequireHTTPS:       envBool("REQUIRE_HTTPS", true),
		TrustProxyHeaders:  envBool("TRUST_PROXY_HEADERS", false),
		AdminBootstrapUser: envStr("ADMIN_BOOTSTRAP_USER", "admin"),
		AdminBootstrapPass: os.Getenv("ADMIN_BOOTSTRAP_PASS"),
		MinAppVersion:      envStr("MIN_APP_VERSION", "1.0.0"),
		OfflineGraceHours:  grace,
		RateLimitPerMin:    rate,
		AdminSessionHours:  sessHours,
		AllowedOrigins:     origins,
	}
}

func envStr(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func envBool(key string, def bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch v {
	case "1", "true", "yes":
		return true
	case "0", "false", "no":
		return false
	default:
		return def
	}
}
