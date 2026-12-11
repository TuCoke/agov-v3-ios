package api

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"autogov.dev/agov-cloud/server/internal/db"
)

type Server struct {
	Store     *db.Store
	FRPSAddr  string
	FRPSToken string
	staticFS  fs.FS

	limitMu  sync.Mutex
	attempts map[string][]time.Time
}

func New(st *db.Store, staticFS fs.FS) *Server {
	frpsAddr := os.Getenv("AGOV_FRPS_ADDR")
	if frpsAddr == "" {
		frpsAddr = "127.0.0.1:7000"
	}
	frpsToken := os.Getenv("AGOV_FRPS_TOKEN")
	if frpsToken == "" {
		frpsToken = "agov-cloud-change-me"
	}
	return &Server{
		Store:     st,
		FRPSAddr:  frpsAddr,
		FRPSToken: frpsToken,
		staticFS:  staticFS,
		attempts:  make(map[string][]time.Time),
	}
}

func (s *Server) allowLogin(key string) bool {
	s.limitMu.Lock()
	defer s.limitMu.Unlock()
	cutoff := time.Now().Add(-10 * time.Minute)
	kept := s.attempts[key][:0]
	for _, t := range s.attempts[key] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	s.attempts[key] = kept
	return len(kept) < 10
}

func (s *Server) recordLoginFailure(key string) {
	s.limitMu.Lock()
	defer s.limitMu.Unlock()
	s.attempts[key] = append(s.attempts[key], time.Now())
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// Health
	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{
			"status":     "ok",
			"service":    "agov-server",
			"serverTime": time.Now().UTC().Format(time.RFC3339),
			"frpsAddr":   s.FRPSAddr,
		})
	})

	// --- Client Auth & Telemetry ---
	mux.HandleFunc("POST /api/v1/auth/login", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
			TOTPCode string `json:"totpCode"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		limitKey := clientIP(r) + ":" + strings.ToLower(strings.TrimSpace(req.Username))
		if !s.allowLogin(limitKey) {
			writeErr(w, 429, "登录失败次数过多，请 10 分钟后再试")
			return
		}
		u, token, err := s.Store.AuthenticateWithTOTP(req.Username, req.Password, req.TOTPCode)
		if err != nil {
			if errors.Is(err, db.ErrTOTPRequired) {
				writeJSON(w, 401, map[string]any{"error": err.Error(), "totpRequired": true})
				return
			}
			s.recordLoginFailure(limitKey)
			writeErr(w, 401, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{
			"token":      token,
			"user":       u,
			"serverTime": time.Now().UTC().Format(time.RFC3339),
		})
	})

	mux.HandleFunc("POST /api/v1/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		s.Store.RevokeSession(token)
		writeJSON(w, 200, map[string]bool{"ok": true})
	})

	mux.HandleFunc("POST /api/v1/auth/password", func(w http.ResponseWriter, r *http.Request) {
		u, ok := s.requireAuth(w, r)
		if !ok {
			return
		}
		var req struct {
			OldPassword string `json:"oldPassword"`
			NewPassword string `json:"newPassword"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		if err := s.Store.ChangePassword(u.ID, req.OldPassword, req.NewPassword); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})

	mux.HandleFunc("POST /api/v1/auth/totp/setup", func(w http.ResponseWriter, r *http.Request) {
		u, ok := s.requireAuth(w, r)
		if !ok {
			return
		}
		secret, uri, err := s.Store.TOTPSetup(u.ID)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]string{"secret": secret, "otpauthUri": uri})
	})

	mux.HandleFunc("POST /api/v1/auth/totp/enable", func(w http.ResponseWriter, r *http.Request) {
		u, ok := s.requireAuth(w, r)
		if !ok {
			return
		}
		var req struct {
			Code string `json:"code"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		if err := s.Store.TOTPEnable(u.ID, req.Code); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})

	mux.HandleFunc("POST /api/v1/auth/totp/disable", func(w http.ResponseWriter, r *http.Request) {
		u, ok := s.requireAuth(w, r)
		if !ok {
			return
		}
		var req struct {
			Code string `json:"code"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		if err := s.Store.TOTPDisable(u.ID, req.Code); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})

	mux.HandleFunc("POST /api/v1/auth/redeem", func(w http.ResponseWriter, r *http.Request) {
		u, ok := s.requireAuth(w, r)
		if !ok {
			return
		}
		var req struct {
			Code string `json:"code"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		updated, err := s.Store.RedeemLicense(u.ID, req.Code)
		if err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"user": updated})
	})

	mux.HandleFunc("POST /api/v1/auth/heartbeat", func(w http.ResponseWriter, r *http.Request) {
		u, ok := s.requireAuth(w, r)
		if !ok {
			return
		}
		var req struct {
			NodeName      string `json:"nodeName"`
			AndroidCount  int    `json:"androidCount"`
			IOSCount      int    `json:"iosCount"`
			VDisplayCount int    `json:"vdisplayCount"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.NodeName == "" {
			req.NodeName = "default-pc"
		}
		_ = s.Store.RecordHeartbeat(u.ID, u.Username, req.NodeName, req.AndroidCount, req.IOSCount, req.VDisplayCount)
		writeJSON(w, 200, map[string]any{
			"user":       u,
			"expired":    time.Now().UTC().After(u.ExpiresAt),
			"serverTime": time.Now().UTC().Format(time.RFC3339),
		})
	})

	mux.HandleFunc("POST /api/v1/stats/report", func(w http.ResponseWriter, r *http.Request) {
		u, ok := s.requireAuth(w, r)
		if !ok {
			return
		}
		var req struct {
			ScriptID string `json:"scriptId"`
			Platform string `json:"platform"`
			Success  bool   `json:"success"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		_ = s.Store.RecordScriptStat(u.ID, req.ScriptID, req.Platform, req.Success)
		writeJSON(w, 200, map[string]bool{"ok": true})
	})

	mux.HandleFunc("POST /api/v1/relay/ticket", func(w http.ResponseWriter, r *http.Request) {
		u, ok := s.requireAuth(w, r)
		if !ok {
			return
		}
		if !u.AllowRelay || time.Now().UTC().After(u.ExpiresAt) {
			writeErr(w, 403, "当前套餐未开通公网 FRP 中继或已到期")
			return
		}
		ticket, exp, err := s.Store.IssueRelayTicket(u.ID)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{
			"ticket":      ticket,
			"frpsAddr":    s.FRPSAddr,
			"frpsToken":   s.FRPSToken,
			"relaySecret": s.Store.RelaySecret(u.ID),
			"userId":      u.ID,
			"expiresAt":   exp.Format(time.RFC3339),
		})
	})

	mux.HandleFunc("POST /api/v1/relay/devices", func(w http.ResponseWriter, r *http.Request) {
		u, ok := s.requireAuth(w, r)
		if !ok {
			return
		}
		if !u.AllowRelay || time.Now().UTC().After(u.ExpiresAt) {
			writeErr(w, 403, "当前套餐未开通公网 FRP 中继或已到期")
			return
		}
		var req struct {
			Node    string           `json:"node"`
			Devices []db.RelayDevice `json:"devices"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		if strings.TrimSpace(req.Node) == "" {
			req.Node = "default-node"
		}
		if err := s.Store.PutRelayDevices(u.ID, req.Node, req.Devices); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "count": len(req.Devices)})
	})

	mux.HandleFunc("GET /api/v1/relay/devices", func(w http.ResponseWriter, r *http.Request) {
		u, ok := s.requireAuth(w, r)
		if !ok {
			return
		}
		list, err := s.Store.ListRelayDevices(u.ID)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, list)
	})

	// Issue a long-lived binding token for a standalone remote phone (4G/5G/remote Wi-Fi).
	mux.HandleFunc("POST /api/v1/relay/device-token", func(w http.ResponseWriter, r *http.Request) {
		u, ok := s.requireAuth(w, r)
		if !ok {
			return
		}
		if !u.AllowRelay || time.Now().UTC().After(u.ExpiresAt) {
			writeErr(w, 403, "当前套餐未开通公网 FRP 中继或已到期")
			return
		}
		var req struct {
			DeviceID string `json:"deviceId"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		tok, err := s.Store.IssueDeviceToken(u.ID, req.DeviceID)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{
			"deviceToken": tok,
			"userId":      u.ID,
			"frpsAddr":    s.FRPSAddr,
		})
	})

	// Standalone phone agent check-in: reports online status + public IPv4/IPv6 + gets fresh FRP ticket.
	mux.HandleFunc("POST /api/v1/device/checkin", func(w http.ResponseWriter, r *http.Request) {
		rawTok := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		u, boundDevID, err := s.Store.ResolveDeviceToken(rawTok)
		if err != nil {
			writeErr(w, 401, err.Error())
			return
		}
		var req struct {
			DeviceID string `json:"deviceId"`
			Name     string `json:"name"`
			Platform string `json:"platform"`
			IPv4     string `json:"ipv4"`
			IPv6     string `json:"ipv6"`
			Port     int    `json:"port"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		devID := strings.TrimSpace(req.DeviceID)
		if devID == "" {
			devID = boundDevID
		}
		if devID == "" {
			writeErr(w, 400, "deviceId 不能为空")
			return
		}
		ipv4 := strings.TrimSpace(req.IPv4)
		if ipv4 == "" {
			if ip := clientIP(r); ip != "" && !strings.Contains(ip, ":") && ip != "127.0.0.1" {
				ipv4 = ip
			}
		}
		if err := s.Store.UpsertRelayDevice(u.ID, db.RelayDevice{
			DeviceID:  devID,
			Name:      req.Name,
			Platform:  req.Platform,
			Node:      "phone-direct",
			IPv4:      ipv4,
			IPv6:      strings.TrimSpace(req.IPv6),
			Port:      req.Port,
			DirectFRP: true,
		}); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		ticket, exp, err := s.Store.IssueRelayTicket(u.ID)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{
			"ticket":      ticket,
			"frpsAddr":    s.FRPSAddr,
			"frpsToken":   s.FRPSToken,
			"relaySecret": s.Store.RelaySecret(u.ID),
			"userId":      u.ID,
			"expiresAt":   exp.Format(time.RFC3339),
		})
	})

	mux.HandleFunc("GET /api/v1/update/latest", func(w http.ResponseWriter, r *http.Request) {
		rel, err := s.Store.LatestRelease(r.URL.Query().Get("channel"))
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"release": rel})
	})

	// --- frps HTTP Plugin Dynamic Auth Hook (supports Login + NewProxy) ---
	mux.HandleFunc("POST /frp/handler", func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Op      string `json:"op"`
			Content struct {
				User struct {
					User  string            `json:"user"`
					Metas map[string]string `json:"metas"`
				} `json:"user"`
				Metas     map[string]string `json:"metas"`
				ProxyName string            `json:"proxy_name"`
				ProxyType string            `json:"proxy_type"`
			} `json:"content"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			writeJSON(w, 200, map[string]any{"reject": true, "reject_reason": "invalid payload"})
			return
		}
		ticket := payload.Content.Metas["token"]
		if ticket == "" {
			ticket = payload.Content.User.Metas["token"]
		}
		u, err := s.Store.ResolveRelayTicket(ticket)
		if err != nil {
			writeJSON(w, 200, map[string]any{"reject": true, "reject_reason": "invalid or expired AGOV relay ticket"})
			return
		}
		if payload.Op == "NewProxy" {
			pt := strings.ToLower(payload.Content.ProxyType)
			if pt != "stcp" && pt != "xtcp" {
				writeJSON(w, 200, map[string]any{"reject": true, "reject_reason": "only stcp/xtcp proxies are permitted"})
				return
			}
			prefix := u.ID + "."
			if !strings.HasPrefix(payload.Content.ProxyName, prefix) {
				writeJSON(w, 200, map[string]any{"reject": true, "reject_reason": "proxy_name must be prefixed by user id"})
				return
			}
		}
		writeJSON(w, 200, map[string]any{"reject": false, "unchange": true})
	})

	// --- Admin Dashboard APIs ---
	mux.HandleFunc("GET /admin/api/overview", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.requireAdmin(w, r); !ok {
			return
		}
		ov, err := s.Store.Overview()
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, ov)
	})

	mux.HandleFunc("GET /admin/api/users", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.requireAdmin(w, r); !ok {
			return
		}
		list, err := s.Store.ListUsers()
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, list)
	})

	mux.HandleFunc("POST /admin/api/users", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.requireAdmin(w, r); !ok {
			return
		}
		var req struct {
			Username     string `json:"username"`
			Password     string `json:"password"`
			Role         string `json:"role"`
			Plan         string `json:"plan"`
			MaxDevices   int    `json:"maxDevices"`
			MaxVDisplays int    `json:"maxVDisplays"`
			AllowIOS     bool   `json:"allowIos"`
			AllowRelay   bool   `json:"allowRelay"`
			Days         int    `json:"days"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		u, err := s.Store.CreateUser(req.Username, req.Password, req.Role, req.Plan, req.MaxDevices, req.MaxVDisplays, req.AllowIOS, req.AllowRelay, req.Days)
		if err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		writeJSON(w, 200, u)
	})

	mux.HandleFunc("GET /admin/api/licenses", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.requireAdmin(w, r); !ok {
			return
		}
		list, err := s.Store.ListLicenses()
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, list)
	})

	mux.HandleFunc("POST /admin/api/licenses/generate", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.requireAdmin(w, r); !ok {
			return
		}
		var req struct {
			Count        int    `json:"count"`
			Plan         string `json:"plan"`
			Days         int    `json:"days"`
			MaxDevices   int    `json:"maxDevices"`
			MaxVDisplays int    `json:"maxVDisplays"`
			AllowIOS     bool   `json:"allowIos"`
			AllowRelay   bool   `json:"allowRelay"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		list, err := s.Store.GenerateLicenses(req.Count, req.Plan, req.Days, req.MaxDevices, req.MaxVDisplays, req.AllowIOS, req.AllowRelay)
		if err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		writeJSON(w, 200, list)
	})

	mux.HandleFunc("DELETE /admin/api/licenses/{code}", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.requireAdmin(w, r); !ok {
			return
		}
		if err := s.Store.RevokeLicense(r.PathValue("code")); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})

	mux.HandleFunc("GET /admin/api/rentals", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.requireAdmin(w, r); !ok {
			return
		}
		list, err := s.Store.ListRentals()
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, list)
	})

	mux.HandleFunc("POST /admin/api/rentals", func(w http.ResponseWriter, r *http.Request) {
		u, ok := s.requireAdmin(w, r)
		if !ok {
			return
		}
		var req struct {
			DeviceID string `json:"deviceId"`
			Renter   string `json:"renter"`
			Days     int    `json:"days"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		rent, err := s.Store.CreateRental(req.DeviceID, u.Username, req.Renter, req.Days)
		if err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		writeJSON(w, 200, rent)
	})

	mux.HandleFunc("POST /admin/api/rentals/{id}/revoke", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.requireAdmin(w, r); !ok {
			return
		}
		if err := s.Store.RevokeRental(r.PathValue("id")); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})

	mux.HandleFunc("GET /admin/api/releases", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.requireAdmin(w, r); !ok {
			return
		}
		list, err := s.Store.ListReleases()
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, list)
	})

	mux.HandleFunc("POST /admin/api/releases", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.requireAdmin(w, r); !ok {
			return
		}
		var rel db.Release
		if err := json.NewDecoder(r.Body).Decode(&rel); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		if err := s.Store.PublishRelease(rel); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})

	if s.staticFS != nil {
		mux.Handle("/", http.FileServer(http.FS(s.staticFS)))
	}

	return withCORS(mux)
}

func (s *Server) requireAuth(w http.ResponseWriter, r *http.Request) (*db.User, bool) {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	u, err := s.Store.UserByToken(strings.TrimSpace(token))
	if err != nil {
		writeErr(w, 401, err.Error())
		return nil, false
	}
	return u, true
}

func (s *Server) requireAdmin(w http.ResponseWriter, r *http.Request) (*db.User, bool) {
	u, ok := s.requireAuth(w, r)
	if !ok {
		return nil, false
	}
	if u.Role != "admin" {
		writeErr(w, 403, "需要管理员权限")
		return nil, false
	}
	return u, true
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
