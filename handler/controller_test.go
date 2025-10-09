package handler

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func createTestFile() (*os.File, error) {
	content := "name,email\nSachin,sachin@gmail.com\nRavi,notanemail"
	tmpFile, err := os.CreateTemp("", "test_*.csv")
	if err != nil {
		return nil, err
	}
	tmpFile.WriteString(content)
	tmpFile.Close()
	return tmpFile, nil
}

func TestUploadHandler(t *testing.T) {
	file, err := createTestFile()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(file.Name())

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("file", filepath.Base(file.Name()))
	f, _ := os.Open(file.Name())
	io.Copy(part, f)
	writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/API/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()

	UploadHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", rec.Code)
	}
}

func TestInvalidUpload(t *testing.T) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/API/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()

	UploadHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected 400, got %d", rec.Code)
	}
}
