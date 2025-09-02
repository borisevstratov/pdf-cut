package main

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestCompressHandler(t *testing.T) {
	r := chi.NewRouter()
	r.Post("/compress", compressHandler)

	// Create a test file
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", filepath.Join("testdata", "dummy.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(filepath.Join("testdata", "dummy.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	_, err = io.Copy(part, file)
	if err != nil {
		t.Fatal(err)
	}
	writer.Close()

	req := httptest.NewRequest("POST", "/compress", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	if contentType := rr.Header().Get("Content-Type"); contentType != "application/pdf" {
		t.Errorf("handler returned wrong content type: got %v want %v",
			contentType, "application/pdf")
	}
}

func TestCompressHandlerWithURL(t *testing.T) {
	// Create a mock server to serve a dummy PDF
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file, err := os.Open(filepath.Join("testdata", "dummy.pdf"))
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		w.Header().Set("Content-Type", "application/pdf")
		io.Copy(w, file)
	}))
	defer mockServer.Close()

	r := chi.NewRouter()
	r.Post("/compress", compressHandler)

	// Create a test file
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	writer.WriteField("url", mockServer.URL)
	writer.Close()

	req := httptest.NewRequest("POST", "/compress", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	if contentType := rr.Header().Get("Content-Type"); contentType != "application/pdf" {
		t.Errorf("handler returned wrong content type: got %v want %v",
			contentType, "application/pdf")
	}
}

func TestExtractHandler(t *testing.T) {
	r := chi.NewRouter()
	r.Post("/extract", extractHandler)

	// Create a test file
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", filepath.Join("testdata", "dummy.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(filepath.Join("testdata", "dummy.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	_, err = io.Copy(part, file)
	if err != nil {
		t.Fatal(err)
	}
	writer.WriteField("pageStart", "1")
	writer.WriteField("pageEnd", "1")
	writer.Close()

	req := httptest.NewRequest("POST", "/extract", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	if contentType := rr.Header().Get("Content-Type"); contentType != "application/pdf" {
		t.Errorf("handler returned wrong content type: got %v want %v",
			contentType, "application/pdf")
	}
}

func TestExtractHandlerWithURL(t *testing.T) {
	// Create a mock server to serve a dummy PDF
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file, err := os.Open(filepath.Join("testdata", "dummy.pdf"))
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		w.Header().Set("Content-Type", "application/pdf")
		io.Copy(w, file)
	}))
	defer mockServer.Close()

	r := chi.NewRouter()
	r.Post("/extract", extractHandler)

	// Create a test request with URL and page range
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	writer.WriteField("url", mockServer.URL)
	writer.WriteField("pageStart", "1")
	writer.WriteField("pageEnd", "1")
	writer.Close()

	req := httptest.NewRequest("POST", "/extract", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	if contentType := rr.Header().Get("Content-Type"); contentType != "application/pdf" {
		t.Errorf("handler returned wrong content type: got %v want %v",
			contentType, "application/pdf")
	}
}

func TestMergeHandlerWithFiles(t *testing.T) {
	r := chi.NewRouter()
	r.Post("/merge", mergeHandler)

	// Create a test file
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part1, err := writer.CreateFormFile("files", filepath.Join("testdata", "dummy.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	file1, err := os.Open(filepath.Join("testdata", "dummy.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	defer file1.Close()
	_, err = io.Copy(part1, file1)
	if err != nil {
		t.Fatal(err)
	}

	part2, err := writer.CreateFormFile("files", filepath.Join("testdata", "dummy.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	file2, err := os.Open(filepath.Join("testdata", "dummy.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	defer file2.Close()
	_, err = io.Copy(part2, file2)
	if err != nil {
		t.Fatal(err)
	}
	writer.Close()

	req := httptest.NewRequest("POST", "/merge", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	if contentType := rr.Header().Get("Content-Type"); contentType != "application/pdf" {
		t.Errorf("handler returned wrong content type: got %v want %v",
			contentType, "application/pdf")
	}
}

func TestMergeHandlerWithURLs(t *testing.T) {
	// Create a mock server to serve a dummy PDF
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file, err := os.Open(filepath.Join("testdata", "dummy.pdf"))
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		w.Header().Set("Content-Type", "application/pdf")
		io.Copy(w, file)
	}))
	defer mockServer.Close()

	r := chi.NewRouter()
	r.Post("/merge", mergeHandler)

	// Create a test file
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	writer.WriteField("urls", `["`+mockServer.URL+`"]`)
	writer.Close()

	req := httptest.NewRequest("POST", "/merge", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	if contentType := rr.Header().Get("Content-Type"); contentType != "application/pdf" {
		t.Errorf("handler returned wrong content type: got %v want %v",
			contentType, "application/pdf")
	}
}

func TestMergeHandlerWithFilesAndURLs(t *testing.T) {
	// Create a mock server to serve a dummy PDF
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file, err := os.Open(filepath.Join("testdata", "dummy.pdf"))
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		w.Header().Set("Content-Type", "application/pdf")
		io.Copy(w, file)
	}))
	defer mockServer.Close()

	r := chi.NewRouter()
	r.Post("/merge", mergeHandler)

	// Create a test file
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("files", filepath.Join("testdata", "dummy.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(filepath.Join("testdata", "dummy.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	_, err = io.Copy(part, file)
	if err != nil {
		t.Fatal(err)
	}
	writer.WriteField("urls", `["`+mockServer.URL+`"]`)
	writer.Close()

	req := httptest.NewRequest("POST", "/merge", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	if contentType := rr.Header().Get("Content-Type"); contentType != "application/pdf" {
		t.Errorf("handler returned wrong content type: got %v want %v",
			contentType, "application/pdf")
	}
}

func TestMergeHandlerNoInput(t *testing.T) {
	r := chi.NewRouter()
	r.Post("/merge", mergeHandler)

	req := httptest.NewRequest("POST", "/merge", strings.NewReader(""))
	req.Header.Set("Content-Type", "multipart/form-data; boundary=---123")

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusBadRequest)
	}
}

func TestHealthHandler(t *testing.T) {
	req, err := http.NewRequest("GET", "/health", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(healthHandler)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	expected := `"service":"pdf-cut"`
	if !strings.Contains(rr.Body.String(), expected) {
		t.Errorf("handler returned unexpected body: got %v want %v",
			rr.Body.String(), expected)
	}
}
