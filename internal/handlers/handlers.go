package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"Morse-Conventer/internal/service"
)

func IndexHandler(w http.ResponseWriter, req *http.Request) {
	http.ServeFile(w, req, "index.html")
}

func UploadHandler(w http.ResponseWriter, req *http.Request) {

	if req.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := req.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "multipart parse error", http.StatusBadRequest)
		return
	}

	file, header, err := req.FormFile("myFile")
	if err != nil {
		http.Error(w, "receiving file error", http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "read file error", http.StatusInternalServerError)
		return
	}
	text := string(data)

	result, err := service.MorseAutoConvert(text)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	extension := filepath.Ext(header.Filename)

	fileName := time.Now().UTC().Format("20060102_150405") + extension

	f, err := os.Create(fileName)
	if err != nil {
		http.Error(w, "file create error", http.StatusInternalServerError)
		return
	}
	defer f.Close()

	if _, err = f.Write([]byte(result)); err != nil {
		http.Error(w, "write result error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))
}
