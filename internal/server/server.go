package server

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/pubsub/gochannel"
	"github.com/aburizalpurnama/project-structure/internal/config"
	"github.com/aburizalpurnama/project-structure/internal/infrastructure/eventbus"
	"github.com/aburizalpurnama/project-structure/internal/modules/catalog"
	"github.com/aburizalpurnama/project-structure/internal/modules/ordering"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	// Driver database PostgreSQL
	_ "github.com/jackc/pgx/v5/stdlib"
)

// Server menyimpan state global aplikasi (Infrastruktur & Router)
type Server struct {
	cfg        *config.Config
	router     *chi.Mux
	db         *sql.DB
	eventbus   *eventbus.InMemory
	outbox     *eventbus.Outbox
	httpServer *http.Server
}

// New menginisialisasi server baru.
// Ini adalah satu-satunya tempat config utuh diterima.
func New(ctx context.Context, cfg *config.Config) (*Server, error) {
	// 1. Inisialisasi Database
	db, err := InitDatabase(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to init database: %w", err)
	}

	// 2. Inisialisasi Router (menggunakan go-chi)
	r := chi.NewRouter()

	// 3. Pasang Global Middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// 4. Initiate Event Bus
	gochan := gochannel.NewGoChannel(
		gochannel.Config{},
		watermill.NewSlogLogger(slog.Default()),
	)

	eb := eventbus.NewInMemory(gochan)
	outbox := eventbus.NewOutbox(db, eb)

	s := &Server{
		cfg:      cfg,
		router:   r,
		db:       db,
		eventbus: eb,
		outbox:   outbox,
	}

	// 5. Rakit semua modul
	s.setupModules(ctx)

	return s, nil
}

// setupModules adalah inti dari Dependency Injection antar modul
func (s *Server) setupModules(ctx context.Context) {
	catalog.InitModule(
		ctx,
		s.db,
		s.router,
		s.eventbus,
	)

	// =========================================================================
	// WIRING MODUL PAYMENT
	// =========================================================================
	// Modul Payment butuh DB, Router, dan API Key Mailgun (untuk kirim resi)
	// Perhatikan: Kita TIDAK mengirim s.cfg ke dalam modul,
	// melainkan hanya mengekstrak string s.cfg.MailgunApiKey.
	// paymentAPI := payment.InitModule(
	// 	s.db,
	// 	s.router,
	// 	s.cfg.MailgunApiKey,
	// 	s.cfg.MailSenderEmail,
	// )

	// =========================================================================
	// WIRING MODUL ORDER
	// =========================================================================
	// Modul Order butuh DB, Router, dan akses ke API Payment (Synchronous Call)
	// Kita injeksikan paymentAPI yang sudah dibuat di atas.
	ordering.InitModule(
		ctx,
		s.db,
		s.router,
		s.eventbus,
		s.outbox,
	)
}

// Start menjalankan HTTP Server
func (s *Server) Start() error {
	addr := fmt.Sprintf(":%d", s.cfg.ServerPort)
	log.Printf("🚀 Starting API Server on %s (Environment: %s)", addr, s.cfg.AppEnv)

	// Gunakan http.Server yang eksplisit
	s.httpServer = &http.Server{
		Addr:    addr,
		Handler: s.router,
	}

	// Ini akan memblokir eksekusi (itulah kenapa dipanggil di goroutine pada main.go)
	return s.httpServer.ListenAndServe()
}

// Shutdown menghentikan server dan menutup semua koneksi dengan aman
func (s *Server) Shutdown(ctx context.Context) error {
	// 1. Matikan HTTP Server (Berhenti menerima request baru, tunggu request lama selesai)
	log.Println("Menutup HTTP Server...")
	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("http server shutdown error: %w", err)
	}

	// 2. Matikan Background Workers (Jika ada worker Outbox, beri sinyal berhenti di sini)
	// outboxWorker.Stop()

	log.Println("Menutup gochannel eventbus...")
	if err := s.eventbus.Close(); err != nil {
		return fmt.Errorf("gochannel eventbus close error: %w", err)
	}

	// 3. Tutup Koneksi Database
	log.Println("Menutup koneksi Database...")
	if err := s.db.Close(); err != nil {
		return fmt.Errorf("database close error: %w", err)
	}

	return nil
}

// =========================================================================
// HELPER FUNCTIONS
// =========================================================================

// InitDatabase merakit DSN dan mengatur connection pooling yang proper
func InitDatabase(cfg *config.Config) (*sql.DB, error) {
	// Menggunakan format DSN yang standar untuk pgx
	var dsn string

	// 1. Cek apakah DATABASE_URL utuh diberikan (misal dari platform PaaS)
	if cfg.DatabaseURL != "" {
		dsn = cfg.DatabaseURL
	} else {
		// 2. Jika tidak ada, rakit dari parameter spesifik (Pendekatan Enterprise K8s)
		dsn = fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
			cfg.DBHost, cfg.DBPort, cfg.DBUsername, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode, cfg.DBTimezone,
		)
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	// Test ping untuk memastikan koneksi valid
	if err := db.Ping(); err != nil {
		return nil, err
	}

	// Best-practice: Setup Connection Pooling berdasarkan config
	db.SetMaxIdleConns(cfg.DBMaxIdleConns)
	db.SetMaxOpenConns(cfg.DBMaxOpenConns)
	db.SetConnMaxLifetime(cfg.DBConnMaxLifetime)

	return db, nil
}
