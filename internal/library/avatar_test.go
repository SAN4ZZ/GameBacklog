package library

import (
	"bytes"
	"image"
	"image/png"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestAvatar сохраняет картинку из одного пикселя и проверяет, что сервер возвращает те же байты.
func TestAvatar(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	handler := New(db, fakeCatalog{}).Routes()
	const path = "/users/1/avatar"

	var picture bytes.Buffer
	pixel := image.NewRGBA(image.Rect(0, 0, 1, 1))
	if err := png.Encode(&picture, pixel); err != nil {
		t.Fatal(err)
	}
	data := picture.Bytes()

	mock.ExpectExec("insert into avatars").WithArgs("1", data).WillReturnResult(sqlmock.NewResult(1, 1))
	upload := httptest.NewRecorder()
	handler.ServeHTTP(upload, httptest.NewRequest("PUT", path, bytes.NewReader(data)))
	if upload.Code != 204 {
		t.Fatal(upload.Code, upload.Body.String())
	}

	mock.ExpectQuery("select data from avatars").WithArgs("1").WillReturnRows(sqlmock.NewRows([]string{"data"}).AddRow(data))
	download := httptest.NewRecorder()
	handler.ServeHTTP(download, httptest.NewRequest("GET", path, nil))
	if download.Code != 200 || !bytes.Equal(download.Body.Bytes(), data) {
		t.Error("аватар не совпадает")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// TestInvalidAvatar проверяет, что сервер отклоняет обычный текст и слишком большой файл.
func TestInvalidAvatar(t *testing.T) {
	handler := New(nil, fakeCatalog{}).Routes()
	const path = "/users/1/avatar"
	invalid := httptest.NewRecorder()
	handler.ServeHTTP(invalid, httptest.NewRequest("PUT", path, bytes.NewReader([]byte("text"))))
	if invalid.Code != 400 {
		t.Error(invalid.Code)
	}

	large := httptest.NewRecorder()
	data := make([]byte, maxAvatarBytes+1)
	handler.ServeHTTP(large, httptest.NewRequest("PUT", path, bytes.NewReader(data)))
	if large.Code != 413 {
		t.Error(large.Code)
	}
}
