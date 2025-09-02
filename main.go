package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/health", healthHandler)
	r.Post("/compress", compressHandler)
	r.Post("/extract", extractHandler)
	r.Post("/merge", mergeHandler)

	fmt.Println("pdf-cut is up and running on http://localhost:8080")
	srv := &http.Server{
		Addr:    ":8080",
		Handler: h2c.NewHandler(r, &http2.Server{}),
	}
	if err := srv.ListenAndServe(); err != nil {
		fmt.Printf("Error starting server: %s\n", err)
	}
}

func getInputFile(r *http.Request) (*os.File, error) {
	url := r.FormValue("url")
	if url != "" {
		resp, err := http.Get(url)
		if err != nil {
			return nil, fmt.Errorf("rror downloading file from %s: %v", url, err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("rror downloading file from %s: status code %d", url, resp.StatusCode)
		}

		inputFile, err := os.CreateTemp("", "url-*.pdf")
		if err != nil {
			return nil, fmt.Errorf("rror creating temporary file for downloaded PDF: %v", err)
		}
		_, err = io.Copy(inputFile, resp.Body)
		if err != nil {
			os.Remove(inputFile.Name()) // Clean up on error
			return nil, fmt.Errorf("rror saving downloaded file: %v", err)
		}
		return inputFile, nil
	} else {
		file, _, err := r.FormFile("file")
		if err != nil {
			return nil, fmt.Errorf("rror retrieving the file: %v", err)
		}
		defer file.Close()

		inputFile, err := os.CreateTemp("", "upload-*.pdf")
		if err != nil {
			return nil, fmt.Errorf("rror creating temporary file: %v", err)
		}
		_, err = io.Copy(inputFile, file)
		if err != nil {
			os.Remove(inputFile.Name()) // Clean up on error
			return nil, fmt.Errorf("rror saving uploaded file: %v", err)
		}
		return inputFile, nil
	}
}

func compressHandler(w http.ResponseWriter, r *http.Request) {
	inputFile, err := getInputFile(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer os.Remove(inputFile.Name())

	// Compress the PDF
	config := model.NewDefaultConfiguration()
	err = api.OptimizeFile(inputFile.Name(), "", config)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error compressing PDF: %v", err), http.StatusInternalServerError)
		return
	}

	// Read the compressed file
	compressedPDF, err := os.ReadFile(inputFile.Name())
	if err != nil {
		http.Error(w, "Error reading compressed file", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Write(compressedPDF)
}

func extractHandler(w http.ResponseWriter, r *http.Request) {
	inputFile, err := getInputFile(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer os.Remove(inputFile.Name())

	pageStartStr := r.FormValue("pageStart")
	if pageStartStr == "" {
		http.Error(w, "Missing pageStart parameter", http.StatusBadRequest)
		return
	}
	pageStart, err := strconv.Atoi(pageStartStr)
	if err != nil {
		http.Error(w, "Invalid pageStart parameter", http.StatusBadRequest)
		return
	}

	pageEndStr := r.FormValue("pageEnd")
	if pageEndStr == "" {
		http.Error(w, "Missing pageEnd parameter", http.StatusBadRequest)
		return
	}
	_, err = strconv.Atoi(pageEndStr)
	if err != nil {
		http.Error(w, "Invalid pageEnd parameter", http.StatusBadRequest)
		return
	}

	// Create a temporary file to store the extracted PDF
	extractedFile, err := os.CreateTemp("", "extracted-*.pdf")
	if err != nil {
		http.Error(w, "Error creating temporary file", http.StatusInternalServerError)
		return
	}
	defer os.Remove(extractedFile.Name())

	// Extract pages from the PDF
	config := model.NewDefaultConfiguration()
	selectedPages := fmt.Sprintf("%d-%s", pageStart, pageEndStr)
	err = api.TrimFile(inputFile.Name(), extractedFile.Name(), []string{selectedPages}, config)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error extracting pages from PDF: %v", err), http.StatusInternalServerError)
		return
	}

	// Read the extracted file
	extractedPDF, err := os.ReadFile(extractedFile.Name())
	if err != nil {
		http.Error(w, "Error reading extracted file", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=extracted.pdf")
	w.Write(extractedPDF)
}

func mergeHandler(w http.ResponseWriter, r *http.Request) {
	// Parse the multipart form
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		http.Error(w, "Error parsing multipart form", http.StatusBadRequest)
		return
	}

	// Create a temporary directory to store the uploaded PDFs
	tempDir, err := os.MkdirTemp("", "merge-*")
	if err != nil {
		http.Error(w, "Error creating temporary directory", http.StatusInternalServerError)
		return
	}
	defer os.RemoveAll(tempDir)

	var filePaths []string

	// Handle uploaded files
	files := r.MultipartForm.File["files"]
	for _, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			http.Error(w, "Error opening uploaded file", http.StatusInternalServerError)
			return
		}
		defer file.Close()

		tempFile, err := os.CreateTemp(tempDir, "upload-*.pdf")
		if err != nil {
			http.Error(w, "Error creating temporary file", http.StatusInternalServerError)
			return
		}

		_, err = io.Copy(tempFile, file)
		if err != nil {
			http.Error(w, "Error saving uploaded file", http.StatusInternalServerError)
			return
		}
		tempFile.Close()
		filePaths = append(filePaths, tempFile.Name())
	}

	// Handle URLs from form data
	urlsJSON := r.FormValue("urls")
	if urlsJSON != "" {
		var urls []string
		if err := json.Unmarshal([]byte(urlsJSON), &urls); err != nil {
			http.Error(w, "Invalid format for URLs", http.StatusBadRequest)
			return
		}

		for _, url := range urls {
			resp, err := http.Get(url)
			if err != nil {
				http.Error(w, fmt.Sprintf("Error downloading file from %s: %v", url, err), http.StatusInternalServerError)
				return
			}
			defer resp.Body.Close()

			tempFile, err := os.CreateTemp(tempDir, "url-*.pdf")
			if err != nil {
				http.Error(w, "Error creating temporary file for downloaded PDF", http.StatusInternalServerError)
				return
			}

			_, err = io.Copy(tempFile, resp.Body)
			if err != nil {
				http.Error(w, "Error saving downloaded file", http.StatusInternalServerError)
				return
			}
			tempFile.Close()
			filePaths = append(filePaths, tempFile.Name())
		}
	}

	if len(filePaths) == 0 {
		http.Error(w, "No files or URLs provided", http.StatusBadRequest)
		return
	}

	// Create a temporary file to store the merged PDF
	mergedFile, err := os.CreateTemp("", "merged-*.pdf")
	if err != nil {
		http.Error(w, "Error creating temporary file", http.StatusInternalServerError)
		return
	}
	defer os.Remove(mergedFile.Name())

	// Merge the PDFs
	config := model.NewDefaultConfiguration()
	err = api.MergeCreateFile(filePaths, mergedFile.Name(), false, config)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error merging PDFs: %v", err), http.StatusInternalServerError)
		return
	}

	// Read the merged file
	mergedPDF, err := os.ReadFile(mergedFile.Name())
	if err != nil {
		http.Error(w, "Error reading merged file", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=merged.pdf")
	w.Write(mergedPDF)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	response := map[string]any{
		"service":   "pdf-cut",
		"status":    "success",
		"timestamp": time.Now().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
