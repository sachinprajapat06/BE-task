package handler

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"be/utils"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type UploadResponse struct {
	ID    string `json:"id,omitempty"`
	Error string `json:"error,omitempty"`
}

// POST /API/upload
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20) // 10MB max
	if err != nil {
		writeError(w, "Unable to parse form: "+err.Error())
		return
	}

	file, header, err := r.FormFile("file") // handled file reading
	if err != nil {
		writeError(w, "File not found in request")
		return
	}
	defer file.Close()

	if !utils.IsValidFileExtension(header.Filename) {
		writeError(w, "Invalid file type, only .csv or .txt allowed")
		return
	}

	if header.Size == 0 {
		writeError(w, "Empty file uploaded")
		return
	}

	reader := csv.NewReader(file) // handle data parsing
	records, err := reader.ReadAll()
	if err != nil {
		writeError(w, "Invalid CSV format")
		return
	}

	if len(records) == 0 {
		writeError(w, "Empty CSV file")
		return
	}

	os.MkdirAll("uploads", os.ModePerm) // Create upload dir if not exists
	id := uuid.New().String()           // Generate unique ID and lock file
	lockPath := filepath.Join("uploads", id+".lock")
	os.WriteFile(lockPath, []byte("processing"), 0644) // mark as in progress

	go processCSV(records, id, lockPath) // process asynchronously

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(UploadResponse{ID: id})
}

// Process CSV in goroutine
func processCSV(records [][]string, id, lockPath string) {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	headerRow := append(records[0], "flag") //added a new flag for email existance
	updatedRecords := [][]string{headerRow}

	for _, row := range records[1:] { //checking each record and if email exist making flag true
		if isRowEmpty(row) {
			continue
		}
		flag := "false"
		for _, field := range row {
			if emailRegex.MatchString(strings.TrimSpace(field)) {
				flag = "true"
				break
			}
		}
		row = append(row, flag)
		updatedRecords = append(updatedRecords, row)
	}

	outputPath := filepath.Join("uploads", fmt.Sprintf("%s.csv", id)) // output file and path creation
	outFile, err := os.Create(outputPath)
	if err != nil {
		fmt.Println("Error creating file:", err)
		os.Remove(lockPath)
		return
	}
	defer outFile.Close()

	writer := csv.NewWriter(outFile)
	writer.WriteAll(updatedRecords)
	writer.Flush()

	os.Remove(lockPath) // mark as completed
}

// GET /API/download/{id}
func DownloadHandler(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"] // getting id
	if id == "" {
		http.Error(w, "Missing file ID", http.StatusBadRequest)
		return
	}

	csvPath := filepath.Join("uploads", id+".csv")
	lockPath := filepath.Join("uploads", id+".lock")

	if _, err := os.Stat(lockPath); err == nil { // if the id is in progress
		w.WriteHeader(http.StatusLocked)
		w.Write([]byte("Job still in progress"))
		return
	}

	if _, err := os.Stat(csvPath); os.IsNotExist(err) { // if the id do not exist
		http.Error(w, "Invalid ID or file not found", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s.csv\"", id))

	file, err := os.Open(csvPath) // getting file
	if err != nil {
		http.Error(w, "Failed to open file", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	io.Copy(w, file) // returning file
}

func writeError(w http.ResponseWriter, msg string) {
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(UploadResponse{Error: msg})
}

func isRowEmpty(row []string) bool {
	for _, v := range row {
		if strings.TrimSpace(v) != "" {
			return false
		}
	}
	return true
}
