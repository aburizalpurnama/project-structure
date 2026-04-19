package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aburizalpurnama/project-structure/internal/config"
	"github.com/aburizalpurnama/project-structure/internal/server"
)

func main() {
	// 1. Load Konfigurasi
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("❌ Gagal memuat konfigurasi: %v", err)
	}

	// 2. Buat channel untuk mendengarkan sinyal interupsi dari OS / Kubernetes
	// SIGINT  = Ctrl+C
	// SIGTERM = Sinyal standar Kubernetes saat mematikan Pod
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop() // Wajib dipanggil untuk membersihkan resource OS

	// 3. Inisialisasi Server & Wiring Modul
	srv, err := server.New(ctx, cfg)
	if err != nil {
		log.Fatalf("❌ Gagal menginisialisasi server: %v", err)
	}

	// 4. Jalankan Server di dalam Goroutine (Background)
	// Agar main thread bisa lanjut mendengarkan sinyal OS
	go func() {
		if err := srv.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("❌ Server error/berhenti paksa: %v", err)
		}
	}()

	// =========================================================================
	// GRACEFUL SHUTDOWN MECHANISM
	// =========================================================================

	// 5. Block main thread di sini sampai ada sinyal masuk
	<-ctx.Done()
	log.Println("🛑 Menerima sinyal shutdown, memulai Graceful Shutdown...")

	// 6. Buat context dengan timeout (misal: 10 detik)
	// Ini batas waktu maksimal bagi aplikasi untuk menyelesaikan request yang masih berjalan.
	// Jika lebih dari 10 detik belum selesai, matikan paksa.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 7. Panggil fungsi Shutdown di server
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("⚠️ Graceful Shutdown gagal (Timeout/Error): %v", err)
	}

	log.Println("✅ Server berhasil dimatikan dengan aman. Goodbye!")
}
