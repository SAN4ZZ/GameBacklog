package library

import (
	"bytes"
	"database/sql"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
)

const maxAvatarBytes = 512 * 1024

// saveAvatar проверяет размер и формат картинки перед сохранением в PostgreSQL.
func (service *Service) saveAvatar(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxAvatarBytes))
	if err != nil {
		http.Error(w, "Изображение слишком большое", 413)
		return
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width > 1024 || cfg.Height > 1024 {
		http.Error(w, "Нужен JPEG или PNG до 1024 × 1024", 400)
		return
	}
	if _, _, err = image.Decode(bytes.NewReader(data)); err != nil {
		http.Error(w, "Повреждённое изображение", 400)
		return
	}
	err = service.storeAvatar(r.Context(), r.PathValue("id"), data)
	if err != nil {
		http.Error(w, "Не удалось сохранить аватар", 400)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// getAvatar возвращает байты картинки или пустой ответ, если аватара пока нет.
func (service *Service) getAvatar(w http.ResponseWriter, r *http.Request) {
	data, err := service.avatarByUser(r.Context(), r.PathValue("id"))
	if err == sql.ErrNoRows {
		w.WriteHeader(204)
		return
	}
	if err != nil {
		http.Error(w, "Не удалось прочитать аватар", 500)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", http.DetectContentType(data))
	w.Write(data)
}
