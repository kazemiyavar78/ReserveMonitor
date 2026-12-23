package main

import (
	"bytes"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestScheduleImageUpload(t *testing.T) {
	dir := t.TempDir()
	router := setupRouter(&clinicState{}, t.TempDir(), dir, uiConfig{Version: 1})

	upload := func(data []byte, remote, forwarded string) int {
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		part, _ := form.CreateFormFile("image", "a.png")
		part.Write(data)
		form.Close()
		req := httptest.NewRequest(http.MethodPost, "/api/schedule-image", &body)
		req.Header.Set("Content-Type", form.FormDataContentType())
		req.Header.Set("X-Requested-With", "fetch")
		if forwarded != "" {
			req.Header.Set("X-Forwarded-For", forwarded)
		}
		req.RemoteAddr = remote
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w.Code
	}

	var picture bytes.Buffer
	png.Encode(&picture, image.NewRGBA(image.Rect(0, 0, 2, 2)))

	if code := upload(picture.Bytes(), "192.168.5.20:1000", "127.0.0.1"); code != http.StatusUnauthorized {
		t.Fatalf("spoofed X-Forwarded-For accepted: %d", code)
	}
	if code := upload([]byte("<html></html>"), "127.0.0.1:1000", ""); code != http.StatusBadRequest {
		t.Fatalf("non-image accepted: %d", code)
	}
	if scheduleImageURL(dir) != "" {
		t.Fatal("no image expected yet")
	}
	if code := upload(picture.Bytes(), "127.0.0.1:1000", ""); code != http.StatusNoContent {
		t.Fatalf("upload failed: %d", code)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, scheduleImageURL(dir), nil))
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("serve failed: %d %s", w.Code, w.Header().Get("Content-Type"))
	}
}
