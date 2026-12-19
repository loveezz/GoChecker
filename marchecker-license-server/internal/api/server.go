package api

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	server "marchecker-license-server"
	"marchecker-license-server/internal/config"
	"marchecker-license-server/internal/crypto"
	"marchecker-license-server/internal/middleware"
	"marchecker-license-server/internal/models"
	"marchecker-license-server/internal/store"
)

const adminCookieName = "mc_admin_session"

// Server exposes the Marchecker License REST API and protected Admin Panel.
type Server struct {
	cfg           config.Config
	store         store.Store
	signer        *crypto.Signer
	clientLimiter *middleware.RateLimiter
	adminLimiter  *middleware.RateLimiter
	mux           *http.ServeMux
}

// NewServer wires routes, middleware, and rate limiters.
func NewServer(cfg config.Config, st store.Store, signer *crypto.Signer) *Server {
	s := &Server{
		cfg:           cfg,
		store:         st,
		signer:        signer,
		clientLimiter: middleware.NewRateLimiter(cfg.RateLimitPerMin, time.Minute),
		adminLimiter:  middleware.NewRateLimiter(20, time.Minute),
		mux:           http.NewServeMux(),
	}
	s.routes()
	return s
}

// Handler returns the root HTTP handler with security headers and HTTPS enforcement.
func (s *Server) Handler() http.Handler {
	return middleware.EnforceHTTPS(s.cfg.RequireHTTPS, s.cfg.TrustProxyHeaders)(s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		middleware.WriteJSON(w, http.StatusOK, map[string]any{
			"ok":     true,
			"keyId":  s.signer.KeyID(),
			"status": "online",
		})
	})

	// Public License Client API (rate limited against key brute-forcing)
	apiWrap := func(h http.HandlerFunc) http.Handler {
		return middleware.SecurityHeaders(false)(middleware.LimitIP(s.clientLimiter, s.cfg.TrustProxyHeaders, h))
	}
	s.mux.Handle("POST /api/v1/license/activate", apiWrap(s.handleActivate))
	s.mux.Handle("POST /api/v1/license/validate", apiWrap(s.handleValidate))
	s.mux.Handle("POST /api/v1/license/deactivate", apiWrap(s.handleDeactivate))
	s.mux.Handle("GET /api/v1/license/status", apiWrap(s.handleStatus))
	s.mux.Handle("POST /api/v1/license/heartbeat", apiWrap(s.handleHeartbeat))

	// Admin Auth
	adminWrap := func(h http.HandlerFunc) http.Handler {
		return middleware.SecurityHeaders(true)(h)
	}
	s.mux.Handle("POST /api/v1/admin/login", adminWrap(middleware.LimitIP(s.adminLimiter, s.cfg.TrustProxyHeaders, s.handleAdminLogin)))
	s.mux.Handle("POST /api/v1/admin/logout", adminWrap(s.requireAdmin(models.RoleViewer, true, s.handleAdminLogout)))
	s.mux.Handle("GET /api/v1/admin/me", adminWrap(s.requireAdmin(models.RoleViewer, false, s.handleAdminMe)))
	s.mux.Handle("GET /api/v1/admin/stats", adminWrap(s.requireAdmin(models.RoleViewer, false, s.handleAdminStats)))
	s.mux.Handle("GET /api/v1/admin/licenses", adminWrap(s.requireAdmin(models.RoleViewer, false, s.handleListLicenses)))
	s.mux.Handle("POST /api/v1/admin/licenses", adminWrap(s.requireAdmin(models.RoleAdmin, true, s.handleCreateLicenses)))
	s.mux.Handle("GET /api/v1/admin/licenses/{id}/activations", adminWrap(s.requireAdmin(models.RoleViewer, false, s.handleListActivations)))
	s.mux.Handle("POST /api/v1/admin/licenses/{id}/deactivate", adminWrap(s.requireAdmin(models.RoleAdmin, true, s.handleAdminDeactivate)))
	s.mux.Handle("POST /api/v1/admin/licenses/{id}/renew", adminWrap(s.requireAdmin(models.RoleAdmin, true, s.handleAdminRenew)))
	s.mux.Handle("POST /api/v1/admin/licenses/{id}/block", adminWrap(s.requireAdmin(models.RoleAdmin, true, s.handleAdminBlock)))
	s.mux.Handle("POST /api/v1/admin/licenses/{id}/unblock", adminWrap(s.requireAdmin(models.RoleAdmin, true, s.handleAdminUnblock)))
	s.mux.Handle("POST /api/v1/admin/licenses/{id}/revoke", adminWrap(s.requireAdmin(models.RoleSuperAdmin, true, s.handleAdminRevoke)))
	s.mux.Handle("GET /api/v1/admin/audit", adminWrap(s.requireAdmin(models.RoleViewer, false, s.handleListAudit)))
	s.mux.Handle("GET /api/v1/admin/users", adminWrap(s.requireAdmin(models.RoleSuperAdmin, false, s.handleListAdmins)))
	s.mux.Handle("POST /api/v1/admin/users", adminWrap(s.requireAdmin(models.RoleSuperAdmin, true, s.handleCreateAdmin)))

	// Embedded Admin Panel UI
	webFS, err := fs.Sub(server.AdminFS, "web")
	if err == nil {
		fileServer := http.StripPrefix("/admin/", http.FileServer(http.FS(webFS)))
		s.mux.Handle("GET /admin/", middleware.SecurityHeaders(true)(fileServer))
		s.mux.HandleFunc("GET /admin", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/admin/", http.StatusFound)
		})
	}
}

func (s *Server) audit(ctx context.Context, action, actor string, licID *string, deviceID, ip string, success bool, msg string) {
	if err := s.store.AddAuditLog(ctx, models.AuditLog{
		EventTime: time.Now().UTC(),
		Action:    action,
		Actor:     actor,
		LicenseID: licID,
		DeviceID:  deviceID,
		IPAddress: ip,
		Success:   success,
		Message:   msg,
	}); err != nil {
		log.Printf("audit log write failed: %v", err)
	}
}

func (s *Server) handleActivate(w http.ResponseWriter, r *http.Request) {
	ip := middleware.ClientIP(r, s.cfg.TrustProxyHeaders)
	var req models.ActivateRequest
	if err := decodeJSON(r, &req); err != nil {
		middleware.WriteJSON(w, http.StatusBadRequest, models.LicenseAPIResponse{OK: false, Status: models.StatusInvalid, Message: "Invalid request payload."})
		return
	}
	req.LicenseKey = crypto.NormalizeKey(req.LicenseKey)
	req.DeviceID = strings.TrimSpace(req.DeviceID)
	if !crypto.ValidateKeyFormat(req.LicenseKey) || len(req.DeviceID) < 8 {
		s.audit(r.Context(), "activate", "client", nil, req.DeviceID, ip, false, "invalid key format or device ID")
		middleware.WriteJSON(w, http.StatusBadRequest, models.LicenseAPIResponse{OK: false, Status: models.StatusInvalid, Message: "License key format must be MC-XXXX-XXXX-XXXX-XXXX."})
		return
	}

	lic, err := s.store.GetLicenseByKeyHash(r.Context(), crypto.HashKey(req.LicenseKey))
	if err != nil {
		s.audit(r.Context(), "activate", "client", nil, req.DeviceID, ip, false, "unknown license key")
		middleware.WriteJSON(w, http.StatusUnauthorized, models.LicenseAPIResponse{OK: false, Status: models.StatusInvalid, Message: "License key not found."})
		return
	}

	effStatus := effectiveStatus(lic, time.Now().UTC())
	if effStatus == models.StatusRevoked || effStatus == models.StatusBlocked || effStatus == models.StatusExpired {
		if effStatus == models.StatusExpired && lic.Status == models.StatusActive {
			lic.Status = models.StatusExpired
			lic.UpdatedAt = time.Now().UTC()
			_ = s.store.UpdateLicense(r.Context(), *lic)
		}
		doc, _ := s.signLicense(lic, req.DeviceID, effStatus, req.Nonce)
		s.audit(r.Context(), "activate", "client", &lic.ID, req.DeviceID, ip, false, "license status "+string(effStatus))
		middleware.WriteJSON(w, http.StatusForbidden, models.LicenseAPIResponse{OK: false, Status: effStatus, Message: statusMessage(effStatus), Document: doc})
		return
	}

	updatedLic, _, err := s.store.ActivateDevice(r.Context(), lic.ID, models.Activation{
		ID:          uuid.NewString(),
		LicenseID:   lic.ID,
		DeviceID:    req.DeviceID,
		DeviceLabel: truncate(req.DeviceLabel, 100),
		AppVersion:  truncate(req.AppVersion, 32),
		AppHash:     truncate(req.AppHash, 128),
		IPAddress:   ip,
	})
	if errors.Is(err, store.ErrDeviceLimitExceeded) {
		s.audit(r.Context(), "activate", "client", &lic.ID, req.DeviceID, ip, false, "device limit exceeded")
		middleware.WriteJSON(w, http.StatusForbidden, models.LicenseAPIResponse{
			OK:      false,
			Status:  models.StatusBlocked,
			Message: "Maximum number of activated devices reached for this license. Deactivate an existing device first.",
		})
		return
	}
	if err != nil {
		middleware.WriteJSON(w, http.StatusInternalServerError, models.LicenseAPIResponse{OK: false, Status: models.StatusInvalid, Message: "Activation failed."})
		return
	}

	doc, err := s.signLicense(updatedLic, req.DeviceID, models.StatusActive, req.Nonce)
	if err != nil {
		middleware.WriteJSON(w, http.StatusInternalServerError, models.LicenseAPIResponse{OK: false, Status: models.StatusInvalid, Message: "Failed to sign license document."})
		return
	}
	s.audit(r.Context(), "activate", "client", &updatedLic.ID, req.DeviceID, ip, true, "device activated")
	middleware.WriteJSON(w, http.StatusOK, models.LicenseAPIResponse{OK: true, Status: models.StatusActive, Message: "License activated successfully.", Document: doc})
}

func (s *Server) handleValidate(w http.ResponseWriter, r *http.Request) {
	s.processValidateOrHeartbeat(w, r, "validate")
}

func (s *Server) handleHeartbeat(w http.ResponseWriter, r *http.Request) {
	s.processValidateOrHeartbeat(w, r, "heartbeat")
}

func (s *Server) processValidateOrHeartbeat(w http.ResponseWriter, r *http.Request, action string) {
	ip := middleware.ClientIP(r, s.cfg.TrustProxyHeaders)
	var req models.ValidateRequest
	if err := decodeJSON(r, &req); err != nil {
		middleware.WriteJSON(w, http.StatusBadRequest, models.LicenseAPIResponse{OK: false, Status: models.StatusInvalid, Message: "Invalid request."})
		return
	}
	lic, err := s.lookupLicense(r.Context(), req.LicenseID, req.LicenseKey)
	if err != nil {
		s.audit(r.Context(), action, "client", nil, req.DeviceID, ip, false, "license not found")
		middleware.WriteJSON(w, http.StatusUnauthorized, models.LicenseAPIResponse{OK: false, Status: models.StatusInvalid, Message: "License not found."})
		return
	}

	now := time.Now().UTC()
	eff := effectiveStatus(lic, now)
	if eff == models.StatusExpired && lic.Status == models.StatusActive {
		lic.Status = models.StatusExpired
		lic.UpdatedAt = now
		_ = s.store.UpdateLicense(r.Context(), *lic)
	}

	act, err := s.store.GetActivation(r.Context(), lic.ID, req.DeviceID)
	if err != nil || act.DeactivatedAt != nil {
		doc, _ := s.signLicense(lic, req.DeviceID, models.StatusPending, req.Nonce)
		s.audit(r.Context(), action, "client", &lic.ID, req.DeviceID, ip, false, "device not active")
		middleware.WriteJSON(w, http.StatusForbidden, models.LicenseAPIResponse{
			OK:       false,
			Status:   models.StatusPending,
			Message:  "This device is not currently activated for this license.",
			Document: doc,
		})
		return
	}

	_ = s.store.TouchActivation(r.Context(), lic.ID, req.DeviceID, ip, truncate(req.AppVersion, 32), truncate(req.AppHash, 128), now)
	doc, err := s.signLicense(lic, req.DeviceID, eff, req.Nonce)
	if err != nil {
		middleware.WriteJSON(w, http.StatusInternalServerError, models.LicenseAPIResponse{OK: false, Status: models.StatusInvalid, Message: "Signing failed."})
		return
	}
	ok := eff == models.StatusActive
	code := http.StatusOK
	if !ok {
		code = http.StatusForbidden
	}
	s.audit(r.Context(), action, "client", &lic.ID, req.DeviceID, ip, ok, "status="+string(eff))
	middleware.WriteJSON(w, code, models.LicenseAPIResponse{OK: ok, Status: eff, Message: statusMessage(eff), Document: doc})
}

func (s *Server) handleDeactivate(w http.ResponseWriter, r *http.Request) {
	ip := middleware.ClientIP(r, s.cfg.TrustProxyHeaders)
	var req models.DeactivateRequest
	if err := decodeJSON(r, &req); err != nil {
		middleware.WriteJSON(w, http.StatusBadRequest, models.LicenseAPIResponse{OK: false, Status: models.StatusInvalid, Message: "Invalid request."})
		return
	}
	lic, err := s.lookupLicense(r.Context(), req.LicenseID, req.LicenseKey)
	if err != nil {
		middleware.WriteJSON(w, http.StatusNotFound, models.LicenseAPIResponse{OK: false, Status: models.StatusInvalid, Message: "License not found."})
		return
	}
	if err := s.store.DeactivateDevice(r.Context(), lic.ID, strings.TrimSpace(req.DeviceID), time.Now().UTC()); err != nil {
		middleware.WriteJSON(w, http.StatusNotFound, models.LicenseAPIResponse{OK: false, Status: models.StatusPending, Message: "Active device binding not found."})
		return
	}
	s.audit(r.Context(), "deactivate", "client", &lic.ID, req.DeviceID, ip, true, "device deactivated by user")
	middleware.WriteJSON(w, http.StatusOK, models.LicenseAPIResponse{OK: true, Status: models.StatusPending, Message: "Device deactivated. You can now activate this license on another device."})
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	licID := strings.TrimSpace(r.URL.Query().Get("licenseId"))
	key := strings.TrimSpace(r.URL.Query().Get("licenseKey"))
	deviceID := strings.TrimSpace(r.URL.Query().Get("deviceId"))
	if licID == "" && key == "" {
		middleware.WriteJSON(w, http.StatusBadRequest, models.LicenseAPIResponse{OK: false, Status: models.StatusInvalid, Message: "Provide licenseId or licenseKey."})
		return
	}
	lic, err := s.lookupLicense(r.Context(), licID, key)
	if err != nil {
		middleware.WriteJSON(w, http.StatusNotFound, models.LicenseAPIResponse{OK: false, Status: models.StatusInvalid, Message: "License not found."})
		return
	}
	eff := effectiveStatus(lic, time.Now().UTC())
	doc, _ := s.signLicense(lic, deviceID, eff, r.URL.Query().Get("nonce"))
	middleware.WriteJSON(w, http.StatusOK, models.LicenseAPIResponse{
		OK:       eff == models.StatusActive,
		Status:   eff,
		Message:  statusMessage(eff),
		Document: doc,
	})
}

func (s *Server) lookupLicense(ctx context.Context, id, key string) (*models.License, error) {
	if strings.TrimSpace(key) != "" {
		norm := crypto.NormalizeKey(key)
		if !crypto.ValidateKeyFormat(norm) {
			return nil, store.ErrNotFound
		}
		return s.store.GetLicenseByKeyHash(ctx, crypto.HashKey(norm))
	}
	if strings.TrimSpace(id) != "" {
		return s.store.GetLicenseByID(ctx, strings.TrimSpace(id))
	}
	return nil, store.ErrNotFound
}

func (s *Server) signLicense(lic *models.License, deviceID string, status models.LicenseStatus, nonce string) (*models.SignedLicenseDocument, error) {
	exp := ""
	if lic.ExpiresAt != nil {
		exp = lic.ExpiresAt.UTC().Format(time.RFC3339)
	}
	return s.signer.SignDocument(models.SignedPayload{
		Version:       1,
		LicenseID:     lic.ID,
		KeyPrefix:     lic.KeyPrefix,
		Type:          lic.Type,
		Status:        status,
		DeviceID:      deviceID,
		MaxDevices:    lic.MaxDevices,
		ActiveDevices: lic.ActiveDevices,
		IssuedAt:      lic.IssuedAt.UTC().Format(time.RFC3339),
		ExpiresAt:     exp,
		ServerTime:    time.Now().UTC().Format(time.RFC3339),
		GraceHours:    s.cfg.OfflineGraceHours,
		MinAppVersion: s.cfg.MinAppVersion,
		Nonce:         truncate(nonce, 64),
	})
}

func effectiveStatus(lic *models.License, now time.Time) models.LicenseStatus {
	if lic.Status == models.StatusRevoked || lic.Status == models.StatusBlocked {
		return lic.Status
	}
	if lic.ExpiresAt != nil && now.After(*lic.ExpiresAt) {
		return models.StatusExpired
	}
	return lic.Status
}

func statusMessage(st models.LicenseStatus) string {
	switch st {
	case models.StatusActive:
		return "License is active."
	case models.StatusExpired:
		return "License has expired. Renew to continue using Marchecker."
	case models.StatusRevoked:
		return "License has been permanently revoked."
	case models.StatusBlocked:
		return "License is temporarily blocked by an administrator."
	case models.StatusPending:
		return "License awaits device activation."
	case models.StatusOfflineGrace:
		return "Operating in temporary offline grace period."
	default:
		return "Invalid license key."
	}
}

// --- Admin Auth & RBAC ---

type adminCtxKey struct{}

type adminContext struct {
	User    *models.AdminUser
	Session *models.AdminSession
}

func (s *Server) requireAdmin(minRole models.AdminRole, checkCSRF bool, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ck, err := r.Cookie(adminCookieName)
		if err != nil || ck.Value == "" {
			middleware.WriteJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "message": "Authentication required."})
			return
		}
		sess, err := s.store.GetAdminSession(r.Context(), crypto.HashToken(ck.Value))
		if err != nil || time.Now().UTC().After(sess.ExpiresAt) {
			middleware.WriteJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "message": "Session expired."})
			return
		}
		if checkCSRF && r.Header.Get("X-CSRF-Token") != sess.CSRFToken {
			middleware.WriteJSON(w, http.StatusForbidden, map[string]any{"ok": false, "message": "Invalid CSRF token."})
			return
		}
		user, err := s.store.GetAdminByID(r.Context(), sess.AdminID)
		if err != nil || user.Disabled {
			middleware.WriteJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "message": "Account disabled."})
			return
		}
		if roleRank(user.Role) < roleRank(minRole) {
			middleware.WriteJSON(w, http.StatusForbidden, map[string]any{"ok": false, "message": "Insufficient role permissions."})
			return
		}
		ctx := context.WithValue(r.Context(), adminCtxKey{}, &adminContext{User: user, Session: sess})
		next(w, r.WithContext(ctx))
	}
}

func getAdminCtx(r *http.Request) *adminContext {
	ac, _ := r.Context().Value(adminCtxKey{}).(*adminContext)
	return ac
}

func roleRank(r models.AdminRole) int {
	switch r {
	case models.RoleSuperAdmin:
		return 3
	case models.RoleAdmin:
		return 2
	case models.RoleViewer:
		return 1
	default:
		return 0
	}
}

func (s *Server) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	ip := middleware.ClientIP(r, s.cfg.TrustProxyHeaders)
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		middleware.WriteJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "Invalid payload."})
		return
	}
	u, err := s.store.GetAdminByUsername(r.Context(), strings.TrimSpace(req.Username))
	if err != nil || u.Disabled || !crypto.VerifyPassword(u.PasswordHash, req.Password) {
		s.audit(r.Context(), "admin_login", req.Username, nil, "", ip, false, "invalid credentials")
		middleware.WriteJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "message": "Invalid username or password."})
		return
	}
	plainTok, tokHash, err := crypto.RandomToken(32)
	if err != nil {
		middleware.WriteJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "message": "Failed to create session."})
		return
	}
	csrf, _, _ := crypto.RandomToken(24)
	now := time.Now().UTC()
	exp := now.Add(time.Duration(s.cfg.AdminSessionHours) * time.Hour)
	if err := s.store.CreateAdminSession(r.Context(), models.AdminSession{
		TokenHash: tokHash,
		AdminID:   u.ID,
		CSRFToken: csrf,
		IPAddress: ip,
		CreatedAt: now,
		ExpiresAt: exp,
	}); err != nil {
		middleware.WriteJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "message": "Session storage error."})
		return
	}
	_ = s.store.UpdateAdminLastLogin(r.Context(), u.ID, now)
	http.SetCookie(w, &http.Cookie{
		Name:     adminCookieName,
		Value:    plainTok,
		Path:     "/",
		Expires:  exp,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   r.TLS != nil || s.cfg.RequireHTTPS,
	})
	s.audit(r.Context(), "admin_login", u.Username, nil, "", ip, true, "admin signed in")
	middleware.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"user":      map[string]any{"id": u.ID, "username": u.Username, "role": u.Role},
		"csrfToken": csrf,
	})
}

func (s *Server) handleAdminLogout(w http.ResponseWriter, r *http.Request) {
	ac := getAdminCtx(r)
	if ac != nil {
		_ = s.store.DeleteAdminSession(r.Context(), ac.Session.TokenHash)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     adminCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
	middleware.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleAdminMe(w http.ResponseWriter, r *http.Request) {
	ac := getAdminCtx(r)
	middleware.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"user":      map[string]any{"id": ac.User.ID, "username": ac.User.Username, "role": ac.User.Role},
		"csrfToken": ac.Session.CSRFToken,
	})
}

func (s *Server) handleAdminStats(w http.ResponseWriter, r *http.Request) {
	st, err := s.store.GetDashboardStats(r.Context())
	if err != nil {
		middleware.WriteJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "message": err.Error()})
		return
	}
	middleware.WriteJSON(w, http.StatusOK, map[string]any{"ok": true, "stats": st, "keyId": s.signer.KeyID()})
}

func (s *Server) handleListLicenses(w http.ResponseWriter, r *http.Request) {
	statusFilter := r.URL.Query().Get("status")
	q := r.URL.Query().Get("q")
	list, err := s.store.ListLicenses(r.Context(), statusFilter, q, 250)
	if err != nil {
		middleware.WriteJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "message": err.Error()})
		return
	}
	middleware.WriteJSON(w, http.StatusOK, map[string]any{"ok": true, "licenses": list})
}

func (s *Server) handleCreateLicenses(w http.ResponseWriter, r *http.Request) {
	ac := getAdminCtx(r)
	ip := middleware.ClientIP(r, s.cfg.TrustProxyHeaders)
	var req models.CreateLicenseRequest
	if err := decodeJSON(r, &req); err != nil {
		middleware.WriteJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "Invalid JSON."})
		return
	}
	switch req.Type {
	case models.LicenseLifetime, models.LicenseMonthly, models.LicenseYearly:
	default:
		middleware.WriteJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "Type must be lifetime, monthly, or yearly."})
		return
	}
	if req.MaxDevices < 1 {
		req.MaxDevices = 1
	}
	if req.MaxDevices > 1000 {
		req.MaxDevices = 1000
	}
	count := req.Count
	if count < 1 {
		count = 1
	}
	if count > 100 {
		count = 100
	}

	now := time.Now().UTC()
	created := make([]models.CreatedLicenseResult, 0, count)
	for i := 0; i < count; i++ {
		rawKey, err := crypto.GenerateLicenseKey()
		if err != nil {
			middleware.WriteJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "message": "Key generation failed."})
			return
		}
		var expiresAt *time.Time
		if req.ValidDays > 0 && req.Type != models.LicenseLifetime {
			exp := now.Add(time.Duration(req.ValidDays) * 24 * time.Hour)
			expiresAt = &exp
		}
		lic := models.License{
			ID:            uuid.NewString(),
			KeyHash:       crypto.HashKey(rawKey),
			KeyPrefix:     crypto.MaskKey(rawKey),
			Type:          req.Type,
			Status:        models.StatusPending,
			MaxDevices:    req.MaxDevices,
			IssuedAt:      now,
			ExpiresAt:     expiresAt,
			CustomerEmail: truncate(req.CustomerEmail, 160),
			Notes:         truncate(req.Notes, 500),
			CreatedBy:     ac.User.Username,
			UpdatedAt:     now,
		}
		if err := s.store.CreateLicense(r.Context(), lic); err != nil {
			middleware.WriteJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "message": err.Error()})
			return
		}
		s.audit(r.Context(), "create_key", ac.User.Username, &lic.ID, "", ip, true, "created "+string(lic.Type)+" key")
		created = append(created, models.CreatedLicenseResult{License: lic, RawKey: rawKey})
	}
	middleware.WriteJSON(w, http.StatusCreated, map[string]any{"ok": true, "created": created})
}

func (s *Server) handleListActivations(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	list, err := s.store.ListActivations(r.Context(), id)
	if err != nil {
		middleware.WriteJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "message": err.Error()})
		return
	}
	middleware.WriteJSON(w, http.StatusOK, map[string]any{"ok": true, "activations": list})
}

func (s *Server) handleAdminDeactivate(w http.ResponseWriter, r *http.Request) {
	ac := getAdminCtx(r)
	ip := middleware.ClientIP(r, s.cfg.TrustProxyHeaders)
	id := r.PathValue("id")
	var req struct {
		DeviceID string `json:"deviceId"`
	}
	if err := decodeJSON(r, &req); err != nil || req.DeviceID == "" {
		middleware.WriteJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "deviceId is required."})
		return
	}
	if err := s.store.DeactivateDevice(r.Context(), id, req.DeviceID, time.Now().UTC()); err != nil {
		middleware.WriteJSON(w, http.StatusNotFound, map[string]any{"ok": false, "message": "Active device not found."})
		return
	}
	s.audit(r.Context(), "admin_deactivate", ac.User.Username, &id, req.DeviceID, ip, true, "deactivated by admin")
	middleware.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleAdminRenew(w http.ResponseWriter, r *http.Request) {
	ac := getAdminCtx(r)
	ip := middleware.ClientIP(r, s.cfg.TrustProxyHeaders)
	id := r.PathValue("id")
	var req models.RenewLicenseRequest
	if err := decodeJSON(r, &req); err != nil {
		middleware.WriteJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "Invalid JSON."})
		return
	}
	lic, err := s.store.GetLicenseByID(r.Context(), id)
	if err != nil {
		middleware.WriteJSON(w, http.StatusNotFound, map[string]any{"ok": false, "message": "License not found."})
		return
	}
	if lic.Status == models.StatusRevoked {
		middleware.WriteJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "Revoked licenses cannot be renewed."})
		return
	}
	now := time.Now().UTC()
	if req.UpgradeToType == models.LicenseLifetime {
		lic.Type = models.LicenseLifetime
		lic.ExpiresAt = nil
	} else {
		if req.UpgradeToType == models.LicenseMonthly || req.UpgradeToType == models.LicenseYearly {
			lic.Type = req.UpgradeToType
		}
		if req.AddDays > 0 {
			base := now
			if lic.ExpiresAt != nil && lic.ExpiresAt.After(now) {
				base = *lic.ExpiresAt
			}
			exp := base.Add(time.Duration(req.AddDays) * 24 * time.Hour)
			lic.ExpiresAt = &exp
		}
	}
	if req.NewMaxDevices >= 1 && req.NewMaxDevices <= 1000 {
		lic.MaxDevices = req.NewMaxDevices
	}
	if lic.Status == models.StatusExpired {
		lic.Status = models.StatusActive
	}
	lic.UpdatedAt = now
	if err := s.store.UpdateLicense(r.Context(), *lic); err != nil {
		middleware.WriteJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "message": err.Error()})
		return
	}
	s.audit(r.Context(), "renew", ac.User.Username, &id, "", ip, true, "license renewed")
	middleware.WriteJSON(w, http.StatusOK, map[string]any{"ok": true, "license": lic})
}

func (s *Server) handleAdminBlock(w http.ResponseWriter, r *http.Request) {
	s.transitionStatus(w, r, models.StatusBlocked, "block")
}

func (s *Server) handleAdminUnblock(w http.ResponseWriter, r *http.Request) {
	s.transitionStatus(w, r, models.StatusActive, "unblock")
}

func (s *Server) handleAdminRevoke(w http.ResponseWriter, r *http.Request) {
	s.transitionStatus(w, r, models.StatusRevoked, "revoke")
}

func (s *Server) transitionStatus(w http.ResponseWriter, r *http.Request, target models.LicenseStatus, action string) {
	ac := getAdminCtx(r)
	ip := middleware.ClientIP(r, s.cfg.TrustProxyHeaders)
	id := r.PathValue("id")
	lic, err := s.store.GetLicenseByID(r.Context(), id)
	if err != nil {
		middleware.WriteJSON(w, http.StatusNotFound, map[string]any{"ok": false, "message": "License not found."})
		return
	}
	if lic.Status == models.StatusRevoked && action != "revoke" {
		middleware.WriteJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "Revoked licenses cannot be reinstated."})
		return
	}
	lic.Status = target
	lic.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateLicense(r.Context(), *lic); err != nil {
		middleware.WriteJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "message": err.Error()})
		return
	}
	s.audit(r.Context(), action, ac.User.Username, &id, "", ip, true, "status -> "+string(target))
	middleware.WriteJSON(w, http.StatusOK, map[string]any{"ok": true, "license": lic})
}

func (s *Server) handleListAudit(w http.ResponseWriter, r *http.Request) {
	licID := strings.TrimSpace(r.URL.Query().Get("licenseId"))
	list, err := s.store.ListAuditLogs(r.Context(), licID, 200)
	if err != nil {
		middleware.WriteJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "message": err.Error()})
		return
	}
	middleware.WriteJSON(w, http.StatusOK, map[string]any{"ok": true, "logs": list})
}

func (s *Server) handleListAdmins(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListAdminUsers(r.Context())
	if err != nil {
		middleware.WriteJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "message": err.Error()})
		return
	}
	middleware.WriteJSON(w, http.StatusOK, map[string]any{"ok": true, "users": list})
}

func (s *Server) handleCreateAdmin(w http.ResponseWriter, r *http.Request) {
	ac := getAdminCtx(r)
	ip := middleware.ClientIP(r, s.cfg.TrustProxyHeaders)
	var req struct {
		Username string           `json:"username"`
		Password string           `json:"password"`
		Role     models.AdminRole `json:"role"`
	}
	if err := decodeJSON(r, &req); err != nil || len(req.Username) < 3 || len(req.Password) < 10 {
		middleware.WriteJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "Username (3+) and password (10+ chars) required."})
		return
	}
	switch req.Role {
	case models.RoleSuperAdmin, models.RoleAdmin, models.RoleViewer:
	default:
		middleware.WriteJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "Invalid role."})
		return
	}
	hash, err := crypto.HashPassword(req.Password)
	if err != nil {
		middleware.WriteJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "message": "Password hash failed."})
		return
	}
	u := models.AdminUser{
		ID:           uuid.NewString(),
		Username:     strings.TrimSpace(req.Username),
		PasswordHash: hash,
		Role:         req.Role,
		CreatedAt:    time.Now().UTC(),
	}
	if err := s.store.CreateAdminUser(r.Context(), u); err != nil {
		middleware.WriteJSON(w, http.StatusConflict, map[string]any{"ok": false, "message": "Username already exists."})
		return
	}
	s.audit(r.Context(), "create_admin", ac.User.Username, nil, "", ip, true, "created "+u.Username+" ("+string(u.Role)+")")
	u.PasswordHash = ""
	middleware.WriteJSON(w, http.StatusCreated, map[string]any{"ok": true, "user": u})
}

func decodeJSON(r *http.Request, target any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(target)
}

func truncate(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) > max {
		return s[:max]
	}
	return s
}
