package db

import (
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const pbkdf2Iterations = 120_000

var ErrTOTPRequired = errors.New("需要两步验证码")

func legacyHash(pw string) string {
	sum := sha256.Sum256([]byte("agov-cloud-v4:" + pw))
	return hex.EncodeToString(sum[:])
}

// hashPassword returns "pbkdf2$<iter>$<salt>$<hash>".
// hashPassword 生成带随机盐的 PBKDF2-SHA256 密码哈希，格式为 "pbkdf2$<iter>$<salt>$<hash>"。
func hashPassword(pw string) string {
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	key, err := pbkdf2.Key(sha256.New, pw, salt, pbkdf2Iterations, 32)
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("pbkdf2$%d$%s$%s", pbkdf2Iterations, hex.EncodeToString(salt), hex.EncodeToString(key))
}

// verifyPassword reports whether pw matches stored and whether stored uses a legacy scheme.
func verifyPassword(stored, pw string) (ok bool, legacy bool) {
	if !strings.HasPrefix(stored, "pbkdf2$") {
		return subtle.ConstantTimeCompare([]byte(stored), []byte(legacyHash(pw))) == 1, true
	}
	parts := strings.Split(stored, "$")
	if len(parts) != 4 {
		return false, false
	}
	iter, err := strconv.Atoi(parts[1])
	if err != nil || iter < 1 {
		return false, false
	}
	salt, err := hex.DecodeString(parts[2])
	if err != nil {
		return false, false
	}
	want, err := hex.DecodeString(parts[3])
	if err != nil {
		return false, false
	}
	got, err := pbkdf2.Key(sha256.New, pw, salt, iter, len(want))
	if err != nil {
		return false, false
	}
	return subtle.ConstantTimeCompare(got, want) == 1, false
}

func (s *Store) migrateSecurity() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);`,
		`CREATE TABLE IF NOT EXISTS relay_devices (
			user_id TEXT NOT NULL,
			device_id TEXT NOT NULL,
			name TEXT NOT NULL DEFAULT '',
			platform TEXT NOT NULL DEFAULT '',
			node TEXT NOT NULL DEFAULT '',
			ipv4 TEXT NOT NULL DEFAULT '',
			ipv6 TEXT NOT NULL DEFAULT '',
			port INTEGER NOT NULL DEFAULT 0,
			direct_frp INTEGER NOT NULL DEFAULT 0,
			updated_at TEXT NOT NULL,
			PRIMARY KEY (user_id, device_id)
		);`,
		`CREATE TABLE IF NOT EXISTS device_tokens (
			token TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			device_id TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		);`,
	}
	for _, st := range stmts {
		if _, err := s.db.Exec(st); err != nil {
			return fmt.Errorf("security migrate: %w", err)
		}
	}
	// Idempotent column additions; the error for an existing column is ignored.
	_, _ = s.db.Exec(`ALTER TABLE users ADD COLUMN totp_secret TEXT NOT NULL DEFAULT ''`)
	_, _ = s.db.Exec(`ALTER TABLE users ADD COLUMN totp_enabled INTEGER NOT NULL DEFAULT 0`)
	_, _ = s.db.Exec(`ALTER TABLE relay_devices ADD COLUMN ipv4 TEXT NOT NULL DEFAULT ''`)
	_, _ = s.db.Exec(`ALTER TABLE relay_devices ADD COLUMN ipv6 TEXT NOT NULL DEFAULT ''`)
	_, _ = s.db.Exec(`ALTER TABLE relay_devices ADD COLUMN port INTEGER NOT NULL DEFAULT 0`)
	_, _ = s.db.Exec(`ALTER TABLE relay_devices ADD COLUMN direct_frp INTEGER NOT NULL DEFAULT 0`)
	return nil
}

func (s *Store) metaGet(key string) string {
	var v string
	_ = s.db.QueryRow(`SELECT value FROM meta WHERE key=?`, key).Scan(&v)
	return v
}

func (s *Store) metaSet(key, value string) error {
	_, err := s.db.Exec(`INSERT INTO meta (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

func (s *Store) serverSecret() []byte {
	if v := s.metaGet("server_secret"); v != "" {
		if b, err := hex.DecodeString(v); err == nil {
			return b
		}
	}
	v := randomHex(32)
	_ = s.metaSet("server_secret", v)
	b, _ := hex.DecodeString(v)
	return b
}

// RelaySecret derives the per-account secret shared by every client of that account.
// Per-device STCP secret keys are derived from it, so the host and the viewer agree
// without exchanging anything out of band.
// RelaySecret 为每个账号派生统一的 FRP 中继主密钥；单设备 STCP/XTCP 密钥由此派生，无需带外交换。
func (s *Store) RelaySecret(userID string) string {
	m := hmac.New(sha256.New, s.serverSecret())
	m.Write([]byte("relay:" + userID))
	return hex.EncodeToString(m.Sum(nil))
}

// EnsureAdmin creates the admin account when no admin exists. When password is empty a
// random one is generated; the returned password is non-empty only if it was created now.
func (s *Store) EnsureAdmin(password string) (created bool, pw string, err error) {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE role='admin'`).Scan(&n); err != nil {
		return false, "", err
	}
	if n > 0 {
		return false, "", nil
	}
	if password == "" {
		password = randomHex(8)
	}
	now := time.Now().UTC()
	_, err = s.db.Exec(`
		INSERT INTO users (id, username, password_hash, role, plan, max_devices, max_vdisplays, allow_ios, allow_relay, expires_at, created_at)
		VALUES ('usr-admin', 'admin', ?, 'admin', 'enterprise', 500, 200, 1, 1, ?, ?)`,
		hashPassword(password), now.AddDate(10, 0, 0).Format(time.RFC3339), now.Format(time.RFC3339))
	if err != nil {
		return false, "", err
	}
	return true, password, nil
}

func (s *Store) ChangePassword(userID, oldPw, newPw string) error {
	if len(newPw) < 8 {
		return errors.New("新密码至少 8 位")
	}
	var stored string
	if err := s.db.QueryRow(`SELECT password_hash FROM users WHERE id=?`, userID).Scan(&stored); err != nil {
		return errors.New("用户不存在")
	}
	if ok, _ := verifyPassword(stored, oldPw); !ok {
		return errors.New("原密码错误")
	}
	if _, err := s.db.Exec(`UPDATE users SET password_hash=? WHERE id=?`, hashPassword(newPw), userID); err != nil {
		return err
	}
	// Invalidate all sessions so a stolen token cannot outlive a password change.
	_, _ = s.db.Exec(`DELETE FROM sessions WHERE user_id=?`, userID)
	return nil
}

// --- TOTP (RFC 6238, SHA-1, 6 digits, 30 s) ---

func totpCode(secret []byte, counter uint64) string {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], counter)
	m := hmac.New(sha1.New, secret)
	m.Write(buf[:])
	sum := m.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	v := (binary.BigEndian.Uint32(sum[off:off+4]) & 0x7fffffff) % 1_000_000
	return fmt.Sprintf("%06d", v)
}

func verifyTOTP(b32secret, code string, now time.Time) bool {
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return false
	}
	secret, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(b32secret))
	if err != nil {
		return false
	}
	c := uint64(now.Unix() / 30)
	for _, d := range []int64{-1, 0, 1} {
		if subtle.ConstantTimeCompare([]byte(totpCode(secret, uint64(int64(c)+d))), []byte(code)) == 1 {
			return true
		}
	}
	return false
}

// TOTPSetup generates (but does not enable) a secret and returns it with an otpauth URI.
// TOTPSetup 生成 RFC 6238 两步验证密钥与 otpauth 二维码 URI（校验通过后才正式启用）。
func (s *Store) TOTPSetup(userID string) (secret, uri string, err error) {
	u, err := s.GetUser(userID)
	if err != nil {
		return "", "", err
	}
	raw := make([]byte, 20)
	_, _ = rand.Read(raw)
	secret = base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw)
	if _, err := s.db.Exec(`UPDATE users SET totp_secret=?, totp_enabled=0 WHERE id=?`, secret, userID); err != nil {
		return "", "", err
	}
	uri = fmt.Sprintf("otpauth://totp/AGOV%%20Cloud:%s?secret=%s&issuer=AGOV%%20Cloud", u.Username, secret)
	return secret, uri, nil
}

func (s *Store) TOTPEnable(userID, code string) error {
	var secret string
	if err := s.db.QueryRow(`SELECT totp_secret FROM users WHERE id=?`, userID).Scan(&secret); err != nil || secret == "" {
		return errors.New("请先生成两步验证密钥")
	}
	if !verifyTOTP(secret, code, time.Now()) {
		return errors.New("验证码错误")
	}
	_, err := s.db.Exec(`UPDATE users SET totp_enabled=1 WHERE id=?`, userID)
	return err
}

func (s *Store) TOTPDisable(userID, code string) error {
	var secret string
	var enabled int
	if err := s.db.QueryRow(`SELECT totp_secret, totp_enabled FROM users WHERE id=?`, userID).Scan(&secret, &enabled); err != nil {
		return err
	}
	if enabled == 0 {
		return nil
	}
	if !verifyTOTP(secret, code, time.Now()) {
		return errors.New("验证码错误")
	}
	_, err := s.db.Exec(`UPDATE users SET totp_enabled=0, totp_secret='' WHERE id=?`, userID)
	return err
}

// --- Relay ---

// ResolveRelayTicket returns the user owning a valid, unexpired ticket on an active relay plan.
func (s *Store) ResolveRelayTicket(ticket string) (*User, error) {
	if ticket == "" {
		return nil, errors.New("missing ticket")
	}
	var userID, exp string
	if err := s.db.QueryRow(`SELECT user_id, expires_at FROM relay_tickets WHERE ticket=?`, ticket).Scan(&userID, &exp); err != nil {
		return nil, errors.New("unknown ticket")
	}
	if t, err := time.Parse(time.RFC3339, exp); err != nil || time.Now().UTC().After(t) {
		return nil, errors.New("ticket expired")
	}
	u, err := s.GetUser(userID)
	if err != nil {
		return nil, err
	}
	if !u.AllowRelay || time.Now().UTC().After(u.ExpiresAt) {
		return nil, errors.New("relay not allowed or plan expired")
	}
	return u, nil
}

type RelayDevice struct {
	DeviceID  string `json:"deviceId"`
	Name      string `json:"name"`
	Platform  string `json:"platform"`
	Node      string `json:"node"`
	IPv4      string `json:"ipv4,omitempty"`
	IPv6      string `json:"ipv6,omitempty"`
	Port      int    `json:"port,omitempty"`
	DirectFRP bool   `json:"directFrp,omitempty"`
	UpdatedAt string `json:"updatedAt"`
}

func (s *Store) IssueDeviceToken(userID, deviceID string) (string, error) {
	tok := "dev-" + randomHex(24)
	_, err := s.db.Exec(`INSERT INTO device_tokens (token, user_id, device_id, created_at) VALUES (?, ?, ?, ?)`,
		tok, userID, strings.TrimSpace(deviceID), time.Now().UTC().Format(time.RFC3339))
	return tok, err
}

func (s *Store) ResolveDeviceToken(token string) (*User, string, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, "", errors.New("missing device token")
	}
	var userID, deviceID string
	if err := s.db.QueryRow(`SELECT user_id, device_id FROM device_tokens WHERE token=?`, token).Scan(&userID, &deviceID); err != nil {
		return nil, "", errors.New("invalid device token")
	}
	u, err := s.GetUser(userID)
	if err != nil {
		return nil, "", err
	}
	if !u.AllowRelay || time.Now().UTC().After(u.ExpiresAt) {
		return nil, "", errors.New("套餐未开通远程中继或已到期")
	}
	return u, deviceID, nil
}

// UpsertRelayDevice updates one device's presence (used by standalone phone agents).
func (s *Store) UpsertRelayDevice(userID string, d RelayDevice) error {
	if strings.TrimSpace(d.DeviceID) == "" {
		return errors.New("deviceId 不能为空")
	}
	df := 0
	if d.DirectFRP {
		df = 1
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(`INSERT OR REPLACE INTO relay_devices (user_id, device_id, name, platform, node, ipv4, ipv6, port, direct_frp, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?)`,
		userID, d.DeviceID, d.Name, d.Platform, d.Node, d.IPv4, d.IPv6, d.Port, df, now)
	return err
}

// PutRelayDevices replaces the set of devices a node exposes through the relay.
func (s *Store) PutRelayDevices(userID, node string, devs []RelayDevice) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM relay_devices WHERE user_id=? AND node=?`, userID, node); err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for _, d := range devs {
		if d.DeviceID == "" {
			continue
		}
		df := 0
		if d.DirectFRP {
			df = 1
		}
		if _, err := tx.Exec(`INSERT OR REPLACE INTO relay_devices (user_id, device_id, name, platform, node, ipv4, ipv6, port, direct_frp, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?)`,
			userID, d.DeviceID, d.Name, d.Platform, node, d.IPv4, d.IPv6, d.Port, df, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) ListRelayDevices(userID string) ([]RelayDevice, error) {
	rows, err := s.db.Query(`SELECT device_id, name, platform, node, ipv4, ipv6, port, direct_frp, updated_at FROM relay_devices WHERE user_id=? ORDER BY node, name`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RelayDevice{}
	for rows.Next() {
		var d RelayDevice
		var df int
		if err := rows.Scan(&d.DeviceID, &d.Name, &d.Platform, &d.Node, &d.IPv4, &d.IPv6, &d.Port, &df, &d.UpdatedAt); err != nil {
			return nil, err
		}
		d.DirectFRP = df != 0
		out = append(out, d)
	}
	return out, rows.Err()
}

// --- Maintenance ---

// Cleanup removes expired sessions, relay tickets and stale relay device records.
func (s *Store) Cleanup() {
	now := time.Now().UTC().Format(time.RFC3339)
	_, _ = s.db.Exec(`DELETE FROM sessions WHERE expires_at < ?`, now)
	_, _ = s.db.Exec(`DELETE FROM relay_tickets WHERE expires_at < ?`, now)
	_, _ = s.db.Exec(`DELETE FROM relay_devices WHERE updated_at < ?`, time.Now().UTC().Add(-24*time.Hour).Format(time.RFC3339))
}

func (s *Store) RevokeSession(token string) {
	if token != "" {
		_, _ = s.db.Exec(`DELETE FROM sessions WHERE token=?`, token)
	}
}

var _ = sql.ErrNoRows
