package main

import (
	"context"
	"embed"
	"flag"
	"log"

	// Library Goose
	"github.com/pressly/goose/v3"

	// Driver PostgreSQL
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/aburizalpurnama/project-structure/internal/config"
	order "github.com/aburizalpurnama/project-structure/internal/modules/ordering"
	"github.com/aburizalpurnama/project-structure/internal/server"
)

// ModuleMigration mendefinisikan struktur untuk eksekusi migrasi tiap modul
type ModuleMigration struct {
	TableName string
	FS        embed.FS // Virtual File System dari embed
	Dir       string   // Path folder di dalam embed
}

func main() {
	// Setup flag command line (misal: go run main.go -cmd=up)
	cmd := flag.String("cmd", "up", "goose command: up, down, status")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("❌ Gagal memuat konfigurasi: %v", err)
	}

	db, err := server.InitDatabase(cfg)
	if err != nil {
		log.Fatalf("❌ Gagal menginisialisasi database: %v", err)
	}
	defer db.Close()

	// TODO: kasih deskripsi lengkap kenapa perlu pake embed
	// Daftarkan modul yang akan dimigrasi menggunakan embed.FS
	modules := []ModuleMigration{
		{
			TableName: "order_schema_migrations",
			FS:        order.MigrationsFS,
			Dir:       order.MigrationsDir,
		},
		// {
		// 	TableName: "payment_schema_migrations",
		// 	FS:        payment.MigrationsFS,
		// 	Dir:       payment.MigrationsDir,
		// },
	}

	// Matikan auto-discovery file fisik, karena kita pakai virtual file system (embed)
	goose.SetBaseFS(nil)

	log.Println("🚀 Memulai proses migrasi database (via go:embed)...")

	for _, module := range modules {
		log.Printf("📦 Memproses migrasi untuk tabel: %s", module.TableName)

		// 1. Set nama tabel tracking spesifik untuk modul ini
		goose.SetTableName(module.TableName)
		goose.SetDialect("postgres")

		// 2. Set Virtual File System (embed.FS) dari modul ini ke Goose
		goose.SetBaseFS(module.FS)

		// 3. Jalankan migrasi
		ctx := context.Background()
		if err := goose.RunContext(ctx, *cmd, db, module.Dir); err != nil {
			log.Fatalf("❌ Gagal menjalankan migrasi untuk %s: %v", module.TableName, err)
		}

		log.Printf("✅ Migrasi selesai untuk: %s\n", module.TableName)
	}

	log.Println("🎉 Semua modul berhasil dimigrasi!")
}
