package app

import (
	"autogov1/v2/core/artifact"
	"autogov1/v2/core/identity/access"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"mime"
	"net/http"
)

var artifacts artifact.Service

func handleArtifacts(w http.ResponseWriter, r *http.Request) {
	actor := identityOf(r.Context())
	if actor.TenantID == "" || !actor.Can(perm.AuditView) {
		http.Error(w, "无权访问执行证据", 403)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	if id := r.URL.Query().Get("id"); id != "" {
		if r.Method != http.MethodGet {
			http.Error(w, "请求方法不支持", 405)
			return
		}
		metadata, err := db.GetArtifact(r.Context(), actor.TenantID, id)
		if err != nil {
			http.Error(w, "证据不存在或已到期", 404)
			return
		}
		run, err := db.GetRun(r.Context(), actor.TenantID, metadata.RunID)
		if err != nil || !visibleRun(actor, run) {
			http.Error(w, "运行不存在或无权访问", 404)
			return
		}
		file, err := artifacts.Blobs.Open(r.Context(), actor.TenantID, id)
		if err != nil {
			http.Error(w, "证据内容不可读取", 503)
			return
		}
		defer file.Close()
		body, err := io.ReadAll(io.LimitReader(file, (16<<20)+1))
		sum := sha256.Sum256(body)
		if err != nil || int64(len(body)) != metadata.Size || hex.EncodeToString(sum[:]) != metadata.SHA256 {
			http.Error(w, "证据摘要核验失败", 503)
			return
		}
		w.Header().Set("Content-Type", metadata.MediaType)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Disposition", "attachment; filename="+id)
		_, _ = w.Write(body)
		return
	}
	runID := r.URL.Query().Get("runId")
	run, err := db.GetRun(r.Context(), actor.TenantID, runID)
	if err != nil || !visibleRun(actor, run) {
		http.Error(w, "运行不存在或无权访问", 404)
		return
	}
	switch r.Method {
	case http.MethodGet:
		items, err := db.RunArtifacts(r.Context(), actor.TenantID, runID)
		if err != nil {
			http.Error(w, "证据列表读取失败", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(items)
	case http.MethodPost:
		if !actor.Can(perm.DeviceControl) {
			http.Error(w, "无权上传执行证据", 403)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 16<<20)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "证据内容超过限制", 413)
			return
		}
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil {
			http.Error(w, "证据类型无效", 400)
			return
		}
		if err := recordDeviceInteraction(r.Context(), run.DeviceID, "artifact.upload", "requested"); err != nil {
			http.Error(w, "审计暂不可写入", 503)
			return
		}
		metadata, err := artifacts.Save(r.Context(), artifact.Metadata{TenantID: actor.TenantID, ActorID: auditActor(actor), RunID: runID, DeviceID: run.DeviceID, MediaType: mediaType}, body)
		if err != nil {
			http.Error(w, "证据保存失败", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(201)
		_ = json.NewEncoder(w).Encode(metadata)
	default:
		http.Error(w, "请求方法不支持", 405)
	}
}
