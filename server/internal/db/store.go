package db

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type User struct {
	ID            string    `json:"id"`
	Username      string    `json:"username"`
	Role          string    `json:"role"` // admin | user | sub
	Plan          string    `json:"plan"` // free | pro | enterprise
	MaxDevices    int       `json:"maxDevices"`
	MaxVDisplays  int       `json:"maxVDisplays"`
	AllowIOS      bool      `json:"allowIos"`
	AllowRelay    bool      `json:"allowRelay"`
	TOTPEnabled   bool      `json:"totpEnabled"`
	ExpiresAt     time.Time `json:"expiresAt"`
	CreatedAt     time.Time `json:"createdAt"`
	OnlineDevices int       `json:"onlineDevices"`
	LastHeartbeat string    `json:"lastHeartbeat,omitempty"`
}

type License struct {
	Code         string `json:"code"`
	Plan         string `json:"plan"`
	Days         int    `json:"days"` // 0 = permanent
	MaxDevices   int    `json:"maxDevices"`
	MaxVDisplays int    `json:"maxVDisplays"`
	AllowIOS     bool   `json:"allowIos"`
	AllowRelay   bool   `json:"allowRelay"`
	UsedBy       string `json:"usedBy,omitempty"`
	UsedAt       string `json:"usedAt,omitempty"`
	Revoked      bool   `json:"revoked"`
	CreatedAt    string `json:"createdAt"`
}

type Rental struct {
	ID        string `json:"id"`
	DeviceID  string `json:"deviceId"`
	OwnerUser string `json:"ownerUser"`
	Renter    string `json:"renter"`
	Days      int    `json:"days"`
	Status    string `json:"status"` // active | expired | revoked
	ExpiresAt string `json:"expiresAt"`
	CreatedAt string `json:"createdAt"`
}

type Release struct {
	Version     string `json:"version"`
	Channel     string `json:"channel"` // stable | beta
	URL         string `json:"url"`
	SHA256      string `json:"sha256"`
	ForceUpdate bool   `json:"forceUpdate"`
	Changelog   string `json:"changelog"`
	CreatedAt   string `json:"createdAt"`
}

type OverviewStats struct {
	TotalUsers       int            `json:"totalUsers"`
	OnlineUsers      int            `json:"onlineUsers"`
	OnlineAndroid    int            `json:"onlineAndroid"`
	OnlineIOS        int            `json:"onlineIos"`
	ActiveVDisplays  int            `json:"activeVDisplays"`
	TotalLicenses    int            `json:"totalLicenses"`
	UnusedLicenses   int            `json:"unusedLicenses"`
	ActiveRentals    int            `json:"activeRentals"`
	ScriptRunsToday  int            `json:"scriptRunsToday"`
	ScriptPassRate   float64        `json:"scriptPassRate"`
	ServerTime       string         `json:"serverTime"`
	ActiveNodes      []NodePresence `json:"activeNodes"`
}

type NodePresence struct {
	UserID        string `json:"userId"`
	Username      string `json:"username"`
	NodeName      string `json:"nodeName"`
	AndroidCount  int    `json:"androidCount"`
	IOSCount      int    `json:"iosCount"`
	VDisplayCount int    `json:"vdisplayCount"`
	UpdatedAt     string `json:"updatedAt"`
}

type Store struct {
	db *sql.DB
}

func Open(dbPath string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dbPath+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Store) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			username TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			role TEXT NOT NULL DEFAULT 'user',
			plan TEXT NOT NULL DEFAULT 'pro',
			max_devices INTEGER NOT NULL DEFAULT 20,
			max_vdisplays INTEGER NOT NULL DEFAULT 10,
			allow_ios INTEGER NOT NULL DEFAULT 1,
			allow_relay INTEGER NOT NULL DEFAULT 1,
			expires_at TEXT NOT NULL,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS sessions (
			token TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			expires_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS licenses (
			code TEXT PRIMARY KEY,
			plan TEXT NOT NULL,
			days INTEGER NOT NULL,
			max_devices INTEGER NOT NULL,
			max_vdisplays INTEGER NOT NULL,
			allow_ios INTEGER NOT NULL DEFAULT 1,
			allow_relay INTEGER NOT NULL DEFAULT 1,
			used_by TEXT NOT NULL DEFAULT '',
			used_at TEXT NOT NULL DEFAULT '',
			revoked INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS node_heartbeats (
			node_key TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			username TEXT NOT NULL,
			node_name TEXT NOT NULL,
			android_count INTEGER NOT NULL DEFAULT 0,
			ios_count INTEGER NOT NULL DEFAULT 0,
			vdisplay_count INTEGER NOT NULL DEFAULT 0,
			updated_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS script_stats (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id TEXT NOT NULL,
			script_id TEXT NOT NULL,
			platform TEXT NOT NULL,
			success INTEGER NOT NULL,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS rentals (
			id TEXT PRIMARY KEY,
			device_id TEXT NOT NULL,
			owner_user TEXT NOT NULL,
			renter TEXT NOT NULL,
			days INTEGER NOT NULL,
			status TEXT NOT NULL DEFAULT 'active',
			expires_at TEXT NOT NULL,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS releases (
			version TEXT PRIMARY KEY,
			channel TEXT NOT NULL DEFAULT 'stable',
			url TEXT NOT NULL,
			sha256 TEXT NOT NULL DEFAULT '',
			force_update INTEGER NOT NULL DEFAULT 0,
			changelog TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS relay_tickets (
			ticket TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			expires_at TEXT NOT NULL
		);`,
	}
	for _, st := range stmts {
		if _, err := s.db.Exec(st); err != nil {
			return fmt.Errorf("server migrate: %w", err)
		}
	}
	if err := s.migrateSecurity(); err != nil {
		return err
	}
	// Seed default admin account if not present (override password with AGOV_ADMIN_PASSWORD)
	adminPw := os.Getenv("AGOV_ADMIN_PASSWORD")
	if adminPw == "" {
		adminPw = "admin123"
	}
	_, _, _ = s.EnsureAdmin(adminPw)
	return nil
}

// --- Auth & Users ---

func (s *Store) Authenticate(username, password string) (*User, string, error) {
	return s.AuthenticateWithTOTP(username, password, "")
}

func (s *Store) AuthenticateWithTOTP(username, password, totpCode string) (*User, string, error) {
	var u User
	var pwHash, exp, created, totpSecret string
	var allowIOS, allowRelay, totpEnabled int
	err := s.db.QueryRow(`SELECT id, username, password_hash, role, plan, max_devices, max_vdisplays, allow_ios, allow_relay, totp_secret, totp_enabled, expires_at, created_at FROM users WHERE username=?`, username).
		Scan(&u.ID, &u.Username, &pwHash, &u.Role, &u.Plan, &u.MaxDevices, &u.MaxVDisplays, &allowIOS, &allowRelay, &totpSecret, &totpEnabled, &exp, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", errors.New("用户名或密码错误")
	}
	if err != nil {
		return nil, "", err
	}
	ok, legacy := verifyPassword(pwHash, password)
	if !ok {
		return nil, "", errors.New("用户名或密码错误")
	}
	if legacy {
		_, _ = s.db.Exec(`UPDATE users SET password_hash=? WHERE id=?`, hashPassword(password), u.ID)
	}
	if totpEnabled != 0 {
		if strings.TrimSpace(totpCode) == "" {
			return nil, "", ErrTOTPRequired
		}
		if !verifyTOTP(totpSecret, totpCode, time.Now()) {
			return nil, "", errors.New("两步验证码错误")
		}
	}
	u.AllowIOS = allowIOS != 0
	u.AllowRelay = allowRelay != 0
	u.TOTPEnabled = totpEnabled != 0
	u.ExpiresAt, _ = time.Parse(time.RFC3339, exp)
	u.CreatedAt, _ = time.Parse(time.RFC3339, created)

	token := randomHex(32)
	_, err = s.db.Exec(`INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)`,
		token, u.ID, time.Now().UTC().Add(30*24*time.Hour).Format(time.RFC3339))
	if err != nil {
		return nil, "", err
	}
	return &u, token, nil
}

func (s *Store) UserByToken(token string) (*User, error) {
	if token == "" {
		return nil, errors.New("missing token")
	}
	var userID, exp string
	err := s.db.QueryRow(`SELECT user_id, expires_at FROM sessions WHERE token=?`, token).Scan(&userID, &exp)
	if err != nil {
		return nil, errors.New("invalid or expired token")
	}
	if t, err := time.Parse(time.RFC3339, exp); err == nil && time.Now().UTC().After(t) {
		return nil, errors.New("session expired")
	}
	return s.GetUser(userID)
}

func (s *Store) GetUser(id string) (*User, error) {
	var u User
	var exp, created string
	var allowIOS, allowRelay, totpEnabled int
	err := s.db.QueryRow(`SELECT id, username, role, plan, max_devices, max_vdisplays, allow_ios, allow_relay, totp_enabled, expires_at, created_at FROM users WHERE id=?`, id).
		Scan(&u.ID, &u.Username, &u.Role, &u.Plan, &u.MaxDevices, &u.MaxVDisplays, &allowIOS, &allowRelay, &totpEnabled, &exp, &created)
	if err != nil {
		return nil, err
	}
	u.AllowIOS = allowIOS != 0
	u.AllowRelay = allowRelay != 0
	u.TOTPEnabled = totpEnabled != 0
	u.ExpiresAt, _ = time.Parse(time.RFC3339, exp)
	u.CreatedAt, _ = time.Parse(time.RFC3339, created)
	return &u, nil
}

func (s *Store) CreateUser(username, password, role, plan string, maxDev, maxVD int, allowIOS, allowRelay bool, days int) (*User, error) {
	if strings.TrimSpace(username) == "" || len(password) < 4 {
		return nil, errors.New("用户名不能为空且密码至少 4 位")
	}
	if role == "" {
		role = "user"
	}
	if plan == "" {
		plan = "pro"
	}
	if maxDev <= 0 {
		maxDev = 20
	}
	if maxVD <= 0 {
		maxVD = 10
	}
	now := time.Now().UTC()
	exp := now.AddDate(10, 0, 0)
	if days > 0 {
		exp = now.Add(time.Duration(days) * 24 * time.Hour)
	}
	id := "usr-" + randomHex(6)
	ai, ar := 0, 0
	if allowIOS {
		ai = 1
	}
	if allowRelay {
		ar = 1
	}
	_, err := s.db.Exec(`
		INSERT INTO users (id, username, password_hash, role, plan, max_devices, max_vdisplays, allow_ios, allow_relay, expires_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, username, hashPassword(password), role, plan, maxDev, maxVD, ai, ar, exp.Format(time.RFC3339), now.Format(time.RFC3339),
	)
	if err != nil {
		return nil, err
	}
	return s.GetUser(id)
}

func (s *Store) ListUsers() ([]User, error) {
	rows, err := s.db.Query(`SELECT id, username, role, plan, max_devices, max_vdisplays, allow_ios, allow_relay, expires_at, created_at FROM users ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []User{}
	for rows.Next() {
		var u User
		var exp, created string
		var ai, ar int
		if err := rows.Scan(&u.ID, &u.Username, &u.Role, &u.Plan, &u.MaxDevices, &u.MaxVDisplays, &ai, &ar, &exp, &created); err != nil {
			return nil, err
		}
		u.AllowIOS = ai != 0
		u.AllowRelay = ar != 0
		u.ExpiresAt, _ = time.Parse(time.RFC3339, exp)
		u.CreatedAt, _ = time.Parse(time.RFC3339, created)
		out = append(out, u)
	}
	return out, rows.Err()
}

// --- Licenses (卡密) ---

func (s *Store) GenerateLicenses(count int, plan string, days, maxDev, maxVD int, allowIOS, allowRelay bool) ([]License, error) {
	if count <= 0 || count > 200 {
		count = 1
	}
	if plan == "" {
		plan = "pro"
	}
	if maxDev <= 0 {
		maxDev = 30
	}
	if maxVD <= 0 {
		maxVD = 20
	}
	ai, ar := 0, 0
	if allowIOS {
		ai = 1
	}
	if allowRelay {
		ar = 1
	}
	now := time.Now().UTC().Format(time.RFC3339)
	out := make([]License, 0, count)
	for i := 0; i < count; i++ {
		raw := strings.ToUpper(randomHex(8))
		code := fmt.Sprintf("AGOV-%s-%s-%s-%s", raw[0:4], raw[4:8], raw[8:12], raw[12:16])
		_, err := s.db.Exec(`
			INSERT INTO licenses (code, plan, days, max_devices, max_vdisplays, allow_ios, allow_relay, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			code, plan, days, maxDev, maxVD, ai, ar, now,
		)
		if err != nil {
			return nil, err
		}
		out = append(out, License{
			Code: code, Plan: plan, Days: days, MaxDevices: maxDev, MaxVDisplays: maxVD,
			AllowIOS: allowIOS, AllowRelay: allowRelay, CreatedAt: now,
		})
	}
	return out, nil
}

func (s *Store) ListLicenses() ([]License, error) {
	rows, err := s.db.Query(`SELECT code, plan, days, max_devices, max_vdisplays, allow_ios, allow_relay, used_by, used_at, revoked, created_at FROM licenses ORDER BY created_at DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []License{}
	for rows.Next() {
		var l License
		var ai, ar, rev int
		if err := rows.Scan(&l.Code, &l.Plan, &l.Days, &l.MaxDevices, &l.MaxVDisplays, &ai, &ar, &l.UsedBy, &l.UsedAt, &rev, &l.CreatedAt); err != nil {
			return nil, err
		}
		l.AllowIOS = ai != 0
		l.AllowRelay = ar != 0
		l.Revoked = rev != 0
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *Store) RedeemLicense(userID, code string) (*User, error) {
	var l License
	var ai, ar, rev int
	err := s.db.QueryRow(`SELECT code, plan, days, max_devices, max_vdisplays, allow_ios, allow_relay, used_by, revoked FROM licenses WHERE code=?`, strings.TrimSpace(code)).
		Scan(&l.Code, &l.Plan, &l.Days, &l.MaxDevices, &l.MaxVDisplays, &ai, &ar, &l.UsedBy, &rev)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("卡密不存在")
	}
	if err != nil {
		return nil, err
	}
	if rev != 0 || l.UsedBy != "" {
		return nil, errors.New("卡密已使用或已作废")
	}

	u, err := s.GetUser(userID)
	if err != nil {
		return nil, err
	}
	base := time.Now().UTC()
	if u.ExpiresAt.After(base) {
		base = u.ExpiresAt
	}
	newExp := base.AddDate(50, 0, 0)
	if l.Days > 0 {
		newExp = base.Add(time.Duration(l.Days) * 24 * time.Hour)
	}
	if _, err := s.db.Exec(`UPDATE licenses SET used_by=?, used_at=? WHERE code=?`, u.Username, time.Now().UTC().Format(time.RFC3339), l.Code); err != nil {
		return nil, err
	}
	if _, err := s.db.Exec(`UPDATE users SET plan=?, max_devices=?, max_vdisplays=?, allow_ios=?, allow_relay=?, expires_at=? WHERE id=?`,
		l.Plan, l.MaxDevices, l.MaxVDisplays, ai, ar, newExp.Format(time.RFC3339), u.ID); err != nil {
		return nil, err
	}
	return s.GetUser(u.ID)
}

func (s *Store) RevokeLicense(code string) error {
	_, err := s.db.Exec(`UPDATE licenses SET revoked=1 WHERE code=?`, code)
	return err
}

// --- Heartbeat & Stats ---

func (s *Store) RecordHeartbeat(userID, username, nodeName string, androidCount, iosCount, vdCount int) error {
	key := userID + ":" + nodeName
	_, err := s.db.Exec(`
		INSERT INTO node_heartbeats (node_key, user_id, username, node_name, android_count, ios_count, vdisplay_count, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(node_key) DO UPDATE SET
			android_count=excluded.android_count, ios_count=excluded.ios_count,
			vdisplay_count=excluded.vdisplay_count, updated_at=excluded.updated_at`,
		key, userID, username, nodeName, androidCount, iosCount, vdCount, time.Now().UTC().Format(time.RFC3339),
	)
	return err
}

func (s *Store) RecordScriptStat(userID, scriptID, platform string, success bool) error {
	okInt := 0
	if success {
		okInt = 1
	}
	_, err := s.db.Exec(`INSERT INTO script_stats (user_id, script_id, platform, success, created_at) VALUES (?, ?, ?, ?, ?)`,
		userID, scriptID, platform, okInt, time.Now().UTC().Format(time.RFC3339))
	return err
}

func (s *Store) Overview() (*OverviewStats, error) {
	now := time.Now().UTC()
	cutoff := now.Add(-2 * time.Minute).Format(time.RFC3339)
	todayPrefix := now.Format("2006-01-02")

	ov := &OverviewStats{
		ServerTime:  now.Format(time.RFC3339),
		ActiveNodes: []NodePresence{},
	}
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&ov.TotalUsers)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM licenses`).Scan(&ov.TotalLicenses)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM licenses WHERE used_by='' AND revoked=0`).Scan(&ov.UnusedLicenses)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM rentals WHERE status='active' AND expires_at > ?`, now.Format(time.RFC3339)).Scan(&ov.ActiveRentals)

	var totalRuns, okRuns int
	_ = s.db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(success), 0) FROM script_stats WHERE created_at LIKE ?`, todayPrefix+"%").Scan(&totalRuns, &okRuns)
	ov.ScriptRunsToday = totalRuns
	if totalRuns > 0 {
		ov.ScriptPassRate = float64(okRuns) * 100 / float64(totalRuns)
	}

	rows, err := s.db.Query(`SELECT user_id, username, node_name, android_count, ios_count, vdisplay_count, updated_at FROM node_heartbeats WHERE updated_at >= ? ORDER BY updated_at DESC`, cutoff)
	if err == nil {
		defer rows.Close()
		userSet := map[string]struct{}{}
		for rows.Next() {
			var n NodePresence
			if rows.Scan(&n.UserID, &n.Username, &n.NodeName, &n.AndroidCount, &n.IOSCount, &n.VDisplayCount, &n.UpdatedAt) == nil {
				ov.ActiveNodes = append(ov.ActiveNodes, n)
				userSet[n.UserID] = struct{}{}
				ov.OnlineAndroid += n.AndroidCount
				ov.OnlineIOS += n.IOSCount
				ov.ActiveVDisplays += n.VDisplayCount
			}
		}
		ov.OnlineUsers = len(userSet)
	}
	return ov, nil
}

// --- Rentals (设备出租) ---

func (s *Store) CreateRental(deviceID, ownerUser, renter string, days int) (*Rental, error) {
	if deviceID == "" || renter == "" {
		return nil, errors.New("设备 ID 和租赁者账号不能为空")
	}
	now := time.Now().UTC()
	exp := now.AddDate(50, 0, 0)
	if days > 0 {
		exp = now.Add(time.Duration(days) * 24 * time.Hour)
	}
	r := Rental{
		ID:        "rent-" + randomHex(6),
		DeviceID:  deviceID,
		OwnerUser: ownerUser,
		Renter:    renter,
		Days:      days,
		Status:    "active",
		ExpiresAt: exp.Format(time.RFC3339),
		CreatedAt: now.Format(time.RFC3339),
	}
	_, err := s.db.Exec(`INSERT INTO rentals (id, device_id, owner_user, renter, days, status, expires_at, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		r.ID, r.DeviceID, r.OwnerUser, r.Renter, r.Days, r.Status, r.ExpiresAt, r.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Store) ListRentals() ([]Rental, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	_, _ = s.db.Exec(`UPDATE rentals SET status='expired' WHERE status='active' AND expires_at <= ?`, now)
	rows, err := s.db.Query(`SELECT id, device_id, owner_user, renter, days, status, expires_at, created_at FROM rentals ORDER BY created_at DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Rental{}
	for rows.Next() {
		var r Rental
		if err := rows.Scan(&r.ID, &r.DeviceID, &r.OwnerUser, &r.Renter, &r.Days, &r.Status, &r.ExpiresAt, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) RevokeRental(id string) error {
	_, err := s.db.Exec(`UPDATE rentals SET status='revoked' WHERE id=?`, id)
	return err
}

// --- Releases (热更新发布) ---

func (s *Store) PublishRelease(rel Release) error {
	if rel.Version == "" || rel.URL == "" {
		return errors.New("版本号和下载地址不能为空")
	}
	if rel.Channel == "" {
		rel.Channel = "stable"
	}
	if rel.CreatedAt == "" {
		rel.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	fu := 0
	if rel.ForceUpdate {
		fu = 1
	}
	_, err := s.db.Exec(`
		INSERT INTO releases (version, channel, url, sha256, force_update, changelog, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(version) DO UPDATE SET channel=excluded.channel, url=excluded.url, sha256=excluded.sha256, force_update=excluded.force_update, changelog=excluded.changelog`,
		rel.Version, rel.Channel, rel.URL, rel.SHA256, fu, rel.Changelog, rel.CreatedAt,
	)
	return err
}

func (s *Store) LatestRelease(channel string) (*Release, error) {
	if channel == "" {
		channel = "stable"
	}
	var r Release
	var fu int
	err := s.db.QueryRow(`SELECT version, channel, url, sha256, force_update, changelog, created_at FROM releases WHERE channel=? ORDER BY created_at DESC LIMIT 1`, channel).
		Scan(&r.Version, &r.Channel, &r.URL, &r.SHA256, &fu, &r.Changelog, &r.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	r.ForceUpdate = fu != 0
	return &r, nil
}

func (s *Store) ListReleases() ([]Release, error) {
	rows, err := s.db.Query(`SELECT version, channel, url, sha256, force_update, changelog, created_at FROM releases ORDER BY created_at DESC LIMIT 50`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Release{}
	for rows.Next() {
		var r Release
		var fu int
		if err := rows.Scan(&r.Version, &r.Channel, &r.URL, &r.SHA256, &fu, &r.Changelog, &r.CreatedAt); err != nil {
			return nil, err
		}
		r.ForceUpdate = fu != 0
		out = append(out, r)
	}
	return out, rows.Err()
}

// --- FRP Relay Ticket ---

func (s *Store) IssueRelayTicket(userID string) (string, time.Time, error) {
	ticket := "frp-" + randomHex(16)
	exp := time.Now().UTC().Add(12 * time.Hour)
	_, err := s.db.Exec(`INSERT INTO relay_tickets (ticket, user_id, expires_at) VALUES (?, ?, ?)`, ticket, userID, exp.Format(time.RFC3339))
	return ticket, exp, err
}

func (s *Store) ValidateRelayTicket(ticket string) bool {
	_, err := s.ResolveRelayTicket(ticket)
	return err == nil
}
