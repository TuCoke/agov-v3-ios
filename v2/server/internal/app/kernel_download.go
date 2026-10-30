package app

import (
	"autogov1/v2/adapters/persistence/sqlstore"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"autogov1/v2/server/internal/release"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

var kernelDownloadSlots = make(chan struct{}, 2)

type kernelDownloadGrant struct {
	Purpose   string              `json:"purpose"`
	Principal operation.Principal `json:"principal"`
	Device    string              `json:"device"`
	Version   string              `json:"version"`
	Arch      string              `json:"arch"`
	SHA256    string              `json:"sha256"`
	ExpiresAt int64               `json:"expiresAt"`
	// System 表示这次下载由服务端自动升级发起,没有真人身份可核对。
	//
	// 【为什么可信】凭证本身是服务端用密钥封出来的(SealSecret),设备改不了内容;
	// 又绑了设备/版本/架构/摘要并 5 分钟过期。所以这里信 System 标记等于信"这是服务端自己签的",
	// 仍然要求设备存在、包存在且摘要一致。
	System bool `json:"system,omitempty"`
}

// kernelDownloadURL 在实际执行时签发短期、定制品的加密下载凭证，不能复用浏览器登录口令。
func kernelDownloadURL(p operation.Principal, input kernelWorkInput) (string, error) {
	base, err := url.Parse(input.URL)
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") || base.Host == "" || base.User != nil {
		return "", fmt.Errorf("内核下载基址无效")
	}
	identityRef := operation.Principal{TenantID: p.TenantID, ActorID: p.ActorID, CredentialID: p.CredentialID, Anonymous: p.Anonymous}
	grant := kernelDownloadGrant{Purpose: "kernel_download_v1", Principal: identityRef, Device: input.Device, Version: input.Version, Arch: input.Arch, SHA256: input.SHA256, ExpiresAt: time.Now().Add(5 * time.Minute).Unix()}
	// 自动升级没有人点按钮,发起身份是 system:kernel-policy —— 下载时按真人身份还原会失败(404)。
	// 打上 System 标记,让下载校验走"服务端自动升级"分支。
	if p.ActorID == kernelSystemActor {
		grant.System = true
	}
	raw, err := json.Marshal(grant)
	if err != nil {
		return "", err
	}
	box := store.SealSecret(string(raw))
	if len(box) == 0 {
		return "", fmt.Errorf("内核下载凭证加密不可用")
	}
	base.Path = "/api/kernels/download"
	base.RawPath = ""
	base.RawQuery = url.Values{"grant": {base64.RawURLEncoding.EncodeToString(box)}}.Encode()
	base.Fragment = ""
	return base.String(), nil
}

// handleKernelDownload 自行验证短期凭证，不能再套浏览器 Cookie 认证导致设备下载总是 401。
func handleKernelDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "请求方法不支持", 405)
		return
	}
	token := r.URL.Query().Get("grant")
	if len(token) == 0 || len(token) > 8192 {
		http.NotFound(w, r)
		return
	}
	box, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	plain, err := store.OpenSecret(box)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var grant kernelDownloadGrant
	if json.Unmarshal([]byte(plain), &grant) != nil || grant.Purpose != "kernel_download_v1" || grant.ExpiresAt <= time.Now().Unix() || grant.ExpiresAt > time.Now().Add(6*time.Minute).Unix() {
		http.NotFound(w, r)
		return
	}
	// 【System 凭证:自动升级没有真人身份】
	// 这种凭证是服务端自己封的、绑死设备/版本/架构/摘要、5 分钟过期,所以不走
	// "还原发起人"那条路(否则每次都 404),但仍然要校验设备归属与包摘要。
	var actor perm.Identity
	if grant.System {
		actor = perm.Identity{TenantID: grant.Principal.TenantID, Role: perm.RoleOwner, Scope: perm.ScopeAll}
	} else {
		resolved, err := currentPrincipal(r.Context(), grant.Principal)
		if err != nil || !resolved.Can(perm.DeviceAdmin) {
			http.NotFound(w, r)
			return
		}
		actor = resolved
	}
	profile, err := db.GetDevice(r.Context(), actor.TenantID, grant.Device)
	if err != nil || !actor.CanTouchDevice(actor.TenantID, profile.Group) {
		http.NotFound(w, r)
		return
	}
	artifact, exists := kernel.Get(grant.Version, grant.Arch)
	if !exists || artifact.SHA256 != grant.SHA256 {
		http.NotFound(w, r)
		return
	}
	select {
	case kernelDownloadSlots <- struct{}{}:
		defer func() { <-kernelDownloadSlots }()
	default:
		w.Header().Set("Retry-After", "3")
		http.Error(w, "内核下载繁忙，请稍后重试", 503)
		return
	}
	file, err := os.Open(artifact.File)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, (128<<20)+1))
	if err != nil || len(data) > 128<<20 {
		http.Error(w, "内核制品不可用", 503)
		return
	}
	digest := sha256.Sum256(data)
	if hex.EncodeToString(digest[:]) != grant.SHA256 {
		http.Error(w, "内核制品摘要已变化", 409)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, "agent.bin", time.Time{}, bytes.NewReader(data))
}
