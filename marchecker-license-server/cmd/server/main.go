package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/google/uuid"

	"marchecker-license-server/internal/api"
	"marchecker-license-server/internal/config"
	"marchecker-license-server/internal/crypto"
	"marchecker-license-server/internal/models"
	"marchecker-license-server/internal/store"
)

func main() {
	cfg := config.Load()

	var signer *crypto.Signer
	var err error
	if cfg.Ed25519PrivateKey != "" {
		signer, err = crypto.NewSignerFromBase64(cfg.Ed25519PrivateKey)
		if err != nil {
			log.Fatalf("invalid ED25519_PRIVATE_KEY: %v", err)
		}
	} else {
		if !cfg.UseDevMemoryStore {
			log.Fatal("ED25519_PRIVATE_KEY is required in production. Run cmd/keygen to generate one.")
		}
		priv, pub, keyID, err := crypto.GenerateKeypair()
		if err != nil {
			log.Fatalf("generate ephemeral keypair: %v", err)
		}
		signer, _ = crypto.NewSignerFromBase64(priv)
		log.Printf("[DEV] Generated ephemeral Ed25519 keyId=%s publicKey=%s", keyID, pub)
	}

	ctx := context.Background()
	var st store.Store
	if cfg.UseDevMemoryStore {
		log.Println("[DEV] Using in-memory store (DEV_MEMORY_STORE=true). Do not use in production.")
		st = store.NewMemoryStore()
	} else {
		if cfg.DatabaseURL == "" {
			log.Fatal("DATABASE_URL (PostgreSQL) is required unless DEV_MEMORY_STORE=true.")
		}
		st, err = store.OpenPostgres(ctx, cfg.DatabaseURL)
		if err != nil {
			log.Fatalf("failed to open PostgreSQL: %v", err)
		}
	}
	defer st.Close()

	// Bootstrap initial superadmin account only when no admin users exist yet.
	if count, err := st.CountAdmins(ctx); err == nil && count == 0 {
		pass := cfg.AdminBootstrapPass
		if pass == "" {
			if cfg.UseDevMemoryStore {
				pass = "marchecker-dev-admin"
				log.Printf("[DEV] Bootstrapped superadmin %q / %q", cfg.AdminBootstrapUser, pass)
			} else {
				log.Fatal("ADMIN_BOOTSTRAP_PASS is required on first boot to create initial superadmin.")
			}
		}
		hash, err := crypto.HashPassword(pass)
		if err != nil {
			log.Fatalf("hash bootstrap password: %v", err)
		}
		if err := st.CreateAdminUser(ctx, models.AdminUser{
			ID:           uuid.NewString(),
			Username:     cfg.AdminBootstrapUser,
			PasswordHash: hash,
			Role:         models.RoleSuperAdmin,
			CreatedAt:    time.Now().UTC(),
		}); err != nil {
			log.Fatalf("create bootstrap admin: %v", err)
		}
	}

	srv := api.NewServer(cfg, st, signer)
	httpSrv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutdownCtx)
	}()

	log.Printf("Marchecker License Server listening on %s (keyId=%s, httpsRequired=%v)", cfg.ListenAddr, signer.KeyID(), cfg.RequireHTTPS)
	if cfg.TLSCertFile != "" && cfg.TLSKeyFile != "" {
		err = httpSrv.ListenAndServeTLS(cfg.TLSCertFile, cfg.TLSKeyFile)
	} else {
		err = httpSrv.ListenAndServe()
	}
	if err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
