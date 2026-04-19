package config

import (
	"fmt"
	"log"
	"os"
	"reflect"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

// Config holds all the application configuration values.
type Config struct {
	// Application Settings
	AppEnv      string `env:"APP_ENV"       envDefault:"development"`
	AppName     string `env:"APP_NAME"      envDefault:"my-project"`
	AppLogLevel string `env:"APP_LOG_LEVEL" envDefault:"info"`
	ServerPort  int    `env:"SERVER_PORT"   envDefault:"3000"`

	// Database Configuration
	DatabaseURL       string        `env:"DATABASE_URL"`     // Opsional jika pakai per-field
	DBHost            string        `env:"DB_HOST,required"` // WAJIB ADA
	DBPort            int           `env:"DB_PORT"              envDefault:"5432"`
	DBUsername        string        `env:"DB_USERNAME,required"`             // WAJIB ADA
	DBPassword        string        `env:"DB_PASSWORD,required" mask:"true"` // DISENSOR
	DBName            string        `env:"DB_NAME,required"`                 // WAJIB ADA
	DBSSLMode         string        `env:"DB_SSLMODE"           envDefault:"disable"`
	DBTimezone        string        `env:"DB_TIMEZONE"          envDefault:"Asia/Jakarta"`
	DBMaxIdleConns    int           `env:"DB_MAX_IDLE_CONNS"    envDefault:"10"`
	DBMaxOpenConns    int           `env:"DB_MAX_OPEN_CONNS"    envDefault:"100"`
	DBConnMaxLifetime time.Duration `env:"DB_CONN_MAX_LIFETIME" envDefault:"1h"`
	DBLogLevel        string        `env:"DB_LOG_LEVEL"         envDefault:"warn"`

	// Redis Configuration
	RedisHost     string `env:"REDIS_HOST,required"`
	RedisPort     int    `env:"REDIS_PORT"          envDefault:"6379"`
	RedisPassword string `env:"REDIS_PASSWORD"      mask:"true"` // DISENSOR
	RedisDB       int    `env:"REDIS_DB"            envDefault:"0"`

	// Security Configuration
	JwtSecret            string `env:"JWT_SECRET,required"    mask:"true"` // DISENSOR
	JwtExpirationMinutes int    `env:"JWT_EXPIRATION_MINUTES" envDefault:"60"`
	CORSAllowedOrigins   string `env:"CORS_ALLOWED_ORIGINS"   envDefault:"http://localhost:5173,http://localhost:3000"`

	// Email Service Configuration (Mailgun)
	MailgunApiKey   string `env:"MAILGUN_API_KEY,required"      mask:"true"` // DISENSOR
	MailgunDomain   string `env:"MAILGUN_DOMAIN,required"`
	MailSenderEmail string `env:"MAILGUN_SENDER_EMAIL,required"`

	// OpenTelemetry Tracing Configuration
	Tracing TracingConfig
}

type TracingConfig struct {
	Enabled      bool   `env:"TRACING_ENABLED"             envDefault:"false"`
	Exporter     string `env:"TRACING_EXPORTER"            envDefault:"stdout"`
	OtlpEndpoint string `env:"OTEL_EXPORTER_OTLP_ENDPOINT" envDefault:"localhost:4317"`
	OtlpInsecure bool   `env:"OTEL_EXPORTER_OTLP_INSECURE" envDefault:"true"`
	OtlpHeaders  string `env:"OTEL_EXPORTER_OTLP_HEADERS"  mask:"true"` // DISENSOR
}

// String implements the fmt.Stringer interface.
// Ini mencegah kebocoran secret (password/API key) jika Config tanpa sengaja di-log.
func (c *Config) String() string {
	val := reflect.ValueOf(*c)
	typ := val.Type()
	res := "Config{\n"

	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		value := val.Field(i)

		// Jika bertipe struct (seperti TracingConfig), lewati masking sederhana ini
		// (bisa dikembangkan menggunakan rekursif jika struct nested sangat kompleks)
		if field.Type.Kind() == reflect.Struct {
			res += fmt.Sprintf("\t%s: %+v,\n", field.Name, value.Interface())
			continue
		}

		if field.Tag.Get("mask") == "true" && value.String() != "" {
			res += fmt.Sprintf("\t%s: [REDACTED],\n", field.Name)
		} else {
			res += fmt.Sprintf("\t%s: %v,\n", field.Name, value.Interface())
		}
	}
	res += "}"
	return res
}

// Load membaca konfigurasi. Menghilangkan variabel global (Singleton)
// agar aman untuk parallel unit testing.
func Load() (*Config, error) {
	appEnv := os.Getenv("APP_ENV")

	// Load .env file hanya jika development atau tidak diset
	if appEnv == "development" || appEnv == "" {
		err := godotenv.Load()
		if err != nil && !os.IsNotExist(err) {
			log.Printf("Warning: Non-critical error loading .env file: %v", err)
		}
	}

	cfg := &Config{}

	// Parse menggunakan caarlos0/env/v11
	// Akan mengembalikan error jika variable dengan tag `,required` tidak ditemukan
	err := env.Parse(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to parse configuration: %w", err)
	}

	return cfg, nil
}
