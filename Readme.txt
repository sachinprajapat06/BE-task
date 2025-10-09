📘 KT Document (Golang)
🧩 Overview

This service provides two main REST APIs to handle CSV file uploads and downloads.
## ⚙️ Features
- Upload CSV/Text files
- Asynchronous background processing
- Adds `true/false` column for email detection
- Download processed files using unique ID
- Validation for file type and size
- RESTful endpoints using Gorilla Mux
- Unit test coverage for upload handler

Endpoints:
Method	Endpoint	Description
POST	/API/upload	Uploads and processes CSV file. Returns a unique job ID.
GET	/API/download/{id}	Downloads the processed CSV using the job ID.


⚙️ Technologies Used

Language: Golang (≥ 1.18)
Libraries:
net/http – HTTP server
encoding/csv – CSV parsing/writing
regexp – Email validation
github.com/google/uuid – Unique ID generation
Storage: Local filesystem (uploads/ directory)


📘 Sample CSV and Output

Input CSV (sample.csv):
name,email,age
Sachin,sachin@gmail.com,28
John,john.doe@example.com,35
Priya,notanemail,27
Ravi,,29

Output CSV (after processing):
name,email,age,flag
Sachin,sachin@gmail.com,28,true
John,john.doe@example.com,35,true
Priya,notanemail,27,false
Ravi,,29,false


⚡ Email Validation

A simple regex is used for email detection:
^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$
This ensures common email formats are recognized correctly.


🧰 How to Run Locally

Step 1: Clone or create the project
mkdir email_csv_uploader
cd email_csv_uploader

Step 2: Add the code

Step 3: Run the server
go run main.go

Server starts on:
http://localhost:8080

Step 4: Upload CSV
curl -X POST -F "file=@sample.csv" http://localhost:8080/API/upload

Step 5: Download processed file
curl -O -J http://localhost:8080/API/download/<uuid>

🚦 HTTP Status Summary
Code	Meaning	Description
200 OK	Success	Download successful
400 Bad Request	Error	Invalid ID or missing file
423 Locked	Processing	Upload still being processed
405 Method Not Allowed	Error	Invalid HTTP method

🧩 Directory & File Management

uploads/

Stores all processed files (<uuid>.csv)

Temporary .lock files indicate jobs in progress

Each upload gets a unique UUID, used as:

uploads/
 ├── 3a1b2c4d.csv
 └── 3a1b2c4d.lock

