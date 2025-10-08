package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"

	"github.com/google/uuid"
)

type UploadResponse struct {
	ID    string `json:"id,omitempty"`
	Error string `json:"error,omitempty"`
}

func main() { // handler
	http.HandleFunc("/API/upload", uploadHandler)
	http.HandleFunc("/API/download/", downloadHandler)

	fmt.Println("Server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { // check for request
		http.Error(w, "Only POST method allowed", http.StatusMethodNotAllowed)
		return
	}

	file, header, err := r.FormFile("file") // handled file reading
	if err != nil {
		writeError(w, "failed to read file: "+err.Error())
		return
	}
	defer file.Close()

	fmt.Printf("Received file: %s\n", header.Filename)

	reader := csv.NewReader(file) // handle data parsing
	records, err := reader.ReadAll()
	if err != nil {
		writeError(w, "failed to parse CSV: "+err.Error())
		return
	}

	if len(records) == 0 {
		writeError(w, "empty CSV file")
		return
	}

	// Create upload dir if not exists
	os.MkdirAll("uploads", os.ModePerm)

	// Generate unique ID and lock file
	id := uuid.New().String()
	lockPath := filepath.Join("uploads", id+".lock")
	os.WriteFile(lockPath, []byte("processing"), 0644) // mark as in progress

	go processCSV(records, id, lockPath) // process asynchronously

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(UploadResponse{ID: id})
}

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
			if emailRegex.MatchString(field) {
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
		fmt.Println("failed to create output file:", err)
		os.Remove(lockPath)
		return
	}
	defer outFile.Close()

	writer := csv.NewWriter(outFile)
	writer.WriteAll(updatedRecords)
	writer.Flush()

	os.Remove(lockPath) // mark as completed
}

func downloadHandler(w http.ResponseWriter, r *http.Request) {
	id := filepath.Base(r.URL.Path) // getting id
	if id == "" {
		http.Error(w, "Missing file ID", http.StatusBadRequest)
		return
	}

	csvPath := filepath.Join("uploads", id+".csv")
	lockPath := filepath.Join("uploads", id+".lock")

	if _, err := os.Stat(lockPath); err == nil { // if the id is in progress
		// job in progress
		w.WriteHeader(http.StatusLocked) // 423
		w.Write([]byte("Job still in progress"))
		return
	}

	if _, err := os.Stat(csvPath); os.IsNotExist(err) { // if the id do not exist
		// invalid ID
		http.Error(w, "Invalid ID or file not found", http.StatusBadRequest)
		return
	}

	// Serve file as blob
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

func isRowEmpty(row []string) bool {
	for _, val := range row {
		if val != "" {
			return false
		}
	}
	return true
}

func writeError(w http.ResponseWriter, msg string) {
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(UploadResponse{Error: msg})
}
