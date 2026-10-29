package app

import (
	"bytes"
	"net/http"
	"strings"
	"time"

	"autogov1/v2/core/artifact/materials"
	"autogov1/v2/core/identity/access"
)

// handleMaterialImage 只读取当前身份的图片目录，不公开目录索引或历史全局文件。
func handleMaterialImage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "请求方法不支持", http.StatusMethodNotAllowed)
		return
	}
	actor := identityOf(r.Context())
	if !actor.Can(perm.MaterialView) {
		http.Error(w, "无权读取素材", http.StatusForbidden)
		return
	}
	lib, err := materials.ForTenantContext(r.Context(), actor.TenantID)
	if err != nil {
		http.Error(w, "无权读取素材", http.StatusForbidden)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/materials/img/")
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\:") || strings.Contains(name, "\x00") {
		http.NotFound(w, r)
		return
	}
	image, err := lib.ReadImage(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if image.ContentType != "" {
		w.Header().Set("Content-Type", image.ContentType)
	}
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, name, time.UnixMilli(image.ModifiedAt), bytes.NewReader(image.Data))
}
