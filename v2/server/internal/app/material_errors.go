package app

import (
	"autogov1/v2/core/artifact/materials"
	"errors"
	"net/http"
)

func materialError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, materials.ErrConflict):
		http.Error(w, "素材版本已变化，请刷新后重试", 409)
	case errors.Is(err, materials.ErrNotFound):
		http.Error(w, "素材不存在", 404)
	case errors.Is(err, materials.ErrInvalid):
		http.Error(w, "素材参数无效", 400)
	case errors.Is(err, materials.ErrQuota):
		http.Error(w, "素材存储容量已满", 409)
	default:
		http.Error(w, "素材保存暂不可用，请检查图片、内容及存储状态", 503)
	}
}
