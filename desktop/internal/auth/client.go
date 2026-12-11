package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type CloudConfig struct {
	ServerURL   string `json:"serverUrl"`
	Token       string `json:"token,omitempty"`
	UserID      string `json:"userId,omitempty"`
	Username    string `json:"username,omitempty"`
	NodeName    string `json:"nodeName,omitempty"`
	Plan        string `json:"plan,omitempty"`
	MaxDevices  int    `json:"maxDevices,omitempty"`
	AllowRelay  bool   `json:"allowRelay,omitempty"`
	TOTPEnabled bool   `json:"totpEnabled,omitempty"`
	ExpiresAt   string `json:"expiresAt,omitempty"`
	FRPSAddr    string `json:"frpsAddr,omitempty"`
	FRPSToken   string `json:"frpsToken,omitempty"`
	FRPTicket   string `json:"frpTicket,omitempty"`
	RelaySecret string `json:"relaySecret,omitempty"`
	RelayMode   string `json:"relayMode,omitempty"` // local | host | viewer
}

type RelayDevice struct {
	DeviceID  string `json:"deviceId"`
	Name      string `json:"name"`
	Platform  string `json:"platform"`
	Node      string `json:"node,omitempty"`
	IPv4      string `json:"ipv4,omitempty"`
	IPv6      string `json:"ipv6,omitempty"`
	Port      int    `json:"port,omitempty"`
	DirectFRP bool   `json:"directFrp,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

type Client struct {
	cfgPath string
	http    *http.Client
	mu      sync.RWMutex
	cfg     CloudConfig
}

func NewClient(dataDir string) *Client {
	hostName, _ := os.Hostname()
	if hostName == "" {
		hostName = "AGOV-PC"
	}
	c := &Client{
		cfgPath: filepath.Join(dataDir, "cloud-session.json"),
		http:    &http.Client{Timeout: 8 * time.Second},
		cfg: CloudConfig{
			ServerURL: "http://127.0.0.1:18880",
			NodeName:  hostName,
			RelayMode: "local",
		},
	}
	if raw, err := os.ReadFile(c.cfgPath); err == nil {
		var saved CloudConfig
		if json.Unmarshal(raw, &saved) == nil {
			if saved.ServerURL == "" {
				saved.ServerURL = "http://127.0.0.1:18880"
			}
			if saved.NodeName == "" {
				saved.NodeName = hostName
			}
			if saved.RelayMode == "" {
				saved.RelayMode = "local"
			}
			c.cfg = saved
		}
	}
	return c
}

func (c *Client) Config() CloudConfig {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.cfg
}

func (c *Client) saveLocked() {
	b, _ := json.MarshalIndent(c.cfg, "", "  ")
	_ = os.WriteFile(c.cfgPath, b, 0o600)
}

func (c *Client) UpdateRelaySettings(serverURL, nodeName, relayMode string) CloudConfig {
	c.mu.Lock()
	defer c.mu.Unlock()
	if strings.TrimSpace(serverURL) != "" {
		c.cfg.ServerURL = strings.TrimRight(strings.TrimSpace(serverURL), "/")
	}
	if strings.TrimSpace(nodeName) != "" {
		c.cfg.NodeName = strings.TrimSpace(nodeName)
	}
	if relayMode != "" {
		c.cfg.RelayMode = relayMode
	}
	c.saveLocked()
	return c.cfg
}

func (c *Client) Login(ctx context.Context, serverURL, username, password string, totpCode ...string) (CloudConfig, error) {
	if strings.TrimSpace(serverURL) != "" {
		c.UpdateRelaySettings(serverURL, "", "")
	}
	base := c.Config().ServerURL
	payload := map[string]string{"username": username, "password": password}
	if len(totpCode) > 0 && strings.TrimSpace(totpCode[0]) != "" {
		payload["totpCode"] = strings.TrimSpace(totpCode[0])
	}
	body, _ := json.Marshal(payload)
	raw, err := c.do(ctx, http.MethodPost, base+"/api/v1/auth/login", "", body)
	if err != nil {
		return c.Config(), err
	}
	var resp struct {
		Token string `json:"token"`
		User  struct {
			ID          string `json:"id"`
			Username    string `json:"username"`
			Plan        string `json:"plan"`
			MaxDevices  int    `json:"maxDevices"`
			AllowRelay  bool   `json:"allowRelay"`
			TOTPEnabled bool   `json:"totpEnabled"`
			ExpiresAt   string `json:"expiresAt"`
		} `json:"user"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return c.Config(), err
	}
	c.mu.Lock()
	c.cfg.Token = resp.Token
	c.cfg.UserID = resp.User.ID
	c.cfg.Username = resp.User.Username
	c.cfg.Plan = resp.User.Plan
	c.cfg.MaxDevices = resp.User.MaxDevices
	c.cfg.AllowRelay = resp.User.AllowRelay
	c.cfg.TOTPEnabled = resp.User.TOTPEnabled
	c.cfg.ExpiresAt = resp.User.ExpiresAt
	c.saveLocked()
	out := c.cfg
	c.mu.Unlock()
	return out, nil
}

func (c *Client) Logout() CloudConfig {
	c.mu.Lock()
	token := c.cfg.Token
	base := c.cfg.ServerURL
	c.cfg.Token = ""
	c.cfg.UserID = ""
	c.cfg.Username = ""
	c.cfg.Plan = ""
	c.cfg.FRPTicket = ""
	c.cfg.RelaySecret = ""
	c.cfg.TOTPEnabled = false
	c.saveLocked()
	out := c.cfg
	c.mu.Unlock()
	if token != "" && base != "" {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_, _ = c.do(ctx, http.MethodPost, base+"/api/v1/auth/logout", token, nil)
		}()
	}
	return out
}

func (c *Client) Redeem(ctx context.Context, code string) (CloudConfig, error) {
	cfg := c.Config()
	if cfg.Token == "" {
		return cfg, errors.New("请先登录云端账号")
	}
	body, _ := json.Marshal(map[string]string{"code": code})
	raw, err := c.do(ctx, http.MethodPost, cfg.ServerURL+"/api/v1/auth/redeem", cfg.Token, body)
	if err != nil {
		return cfg, err
	}
	var resp struct {
		User struct {
			Plan       string `json:"plan"`
			MaxDevices int    `json:"maxDevices"`
			AllowRelay bool   `json:"allowRelay"`
			ExpiresAt  string `json:"expiresAt"`
		} `json:"user"`
	}
	if json.Unmarshal(raw, &resp) == nil {
		c.mu.Lock()
		c.cfg.Plan = resp.User.Plan
		c.cfg.MaxDevices = resp.User.MaxDevices
		c.cfg.AllowRelay = resp.User.AllowRelay
		c.cfg.ExpiresAt = resp.User.ExpiresAt
		c.saveLocked()
		cfg = c.cfg
		c.mu.Unlock()
	}
	return cfg, nil
}

func (c *Client) RequestRelayTicket(ctx context.Context) (CloudConfig, error) {
	cfg := c.Config()
	if cfg.Token == "" {
		return cfg, errors.New("请先登录云端账号")
	}
	raw, err := c.do(ctx, http.MethodPost, cfg.ServerURL+"/api/v1/relay/ticket", cfg.Token, nil)
	if err != nil {
		return cfg, err
	}
	var resp struct {
		Ticket      string `json:"ticket"`
		FRPSAddr    string `json:"frpsAddr"`
		FRPSToken   string `json:"frpsToken"`
		RelaySecret string `json:"relaySecret"`
		UserID      string `json:"userId"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return cfg, err
	}
	c.mu.Lock()
	c.cfg.FRPTicket = resp.Ticket
	c.cfg.FRPSAddr = resp.FRPSAddr
	if resp.FRPSToken != "" {
		c.cfg.FRPSToken = resp.FRPSToken
	}
	if resp.RelaySecret != "" {
		c.cfg.RelaySecret = resp.RelaySecret
	}
	if resp.UserID != "" {
		c.cfg.UserID = resp.UserID
	}
	c.saveLocked()
	out := c.cfg
	c.mu.Unlock()
	return out, nil
}

func (c *Client) ReportRelayDevices(ctx context.Context, devices []RelayDevice) error {
	cfg := c.Config()
	if cfg.Token == "" || cfg.ServerURL == "" {
		return errors.New("请先登录云端账号")
	}
	body, _ := json.Marshal(map[string]any{
		"node":    cfg.NodeName,
		"devices": devices,
	})
	_, err := c.do(ctx, http.MethodPost, cfg.ServerURL+"/api/v1/relay/devices", cfg.Token, body)
	return err
}

func (c *Client) ListRelayDevices(ctx context.Context) ([]RelayDevice, error) {
	cfg := c.Config()
	if cfg.Token == "" || cfg.ServerURL == "" {
		return nil, errors.New("请先登录云端账号")
	}
	raw, err := c.do(ctx, http.MethodGet, cfg.ServerURL+"/api/v1/relay/devices", cfg.Token, nil)
	if err != nil {
		return nil, err
	}
	var out []RelayDevice
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) IssueDeviceToken(ctx context.Context, deviceID string) (string, error) {
	cfg := c.Config()
	if cfg.Token == "" || cfg.ServerURL == "" {
		return "", errors.New("请先登录云端账号")
	}
	body, _ := json.Marshal(map[string]string{"deviceId": deviceID})
	raw, err := c.do(ctx, http.MethodPost, cfg.ServerURL+"/api/v1/relay/device-token", cfg.Token, body)
	if err != nil {
		return "", err
	}
	var resp struct {
		DeviceToken string `json:"deviceToken"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil || resp.DeviceToken == "" {
		return "", errors.New("服务端未返回设备绑定令牌")
	}
	return resp.DeviceToken, nil
}

func (c *Client) ChangePassword(ctx context.Context, oldPw, newPw string) error {
	cfg := c.Config()
	if cfg.Token == "" {
		return errors.New("请先登录云端账号")
	}
	body, _ := json.Marshal(map[string]string{"oldPassword": oldPw, "newPassword": newPw})
	_, err := c.do(ctx, http.MethodPost, cfg.ServerURL+"/api/v1/auth/password", cfg.Token, body)
	return err
}

func (c *Client) SendHeartbeat(ctx context.Context, androidCount, iosCount, vdCount int) error {
	cfg := c.Config()
	if cfg.Token == "" || cfg.ServerURL == "" {
		return nil
	}
	body, _ := json.Marshal(map[string]any{
		"nodeName":      cfg.NodeName,
		"androidCount":  androidCount,
		"iosCount":      iosCount,
		"vdisplayCount": vdCount,
	})
	_, err := c.do(ctx, http.MethodPost, cfg.ServerURL+"/api/v1/auth/heartbeat", cfg.Token, body)
	return err
}

func (c *Client) do(ctx context.Context, method, url, token string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var er struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(data, &er) == nil && er.Error != "" {
			return nil, errors.New(er.Error)
		}
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	return data, nil
}
