package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const storageRoot = "./storage"

var mu sync.Mutex

func getPath(p string) (string, error) {
	if p == "" {
		return "", errors.New("path is empty")
	}

	cleanPath := filepath.Clean(p)
	if cleanPath == "." || cleanPath == string(filepath.Separator) {
		return "", errors.New("invalid path")
	}
	if strings.Contains(cleanPath, "..") {
		return "", errors.New("path contains '..'")
	}

	return filepath.Join(storageRoot, cleanPath), nil
}

func ensureParentDir(path string) error {
	return os.MkdirAll(filepath.Dir(path), 0755)
}

func copyFile(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("source is not a regular file")
	}

	if err := ensureParentDir(dst); err != nil {
		return err
	}

	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() {
		if err := in.Close(); err != nil {
			log.Println(err)
		}
	}()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer func() {
		if err := out.Close(); err != nil {
			log.Println(err)
		}
	}()

	_, err = io.Copy(out, in)
	if err != nil {
		return err
	}

	return out.Sync()
}

func getFile(w http.ResponseWriter, r *http.Request) {
	path, err := getPath(r.PathValue("filepath"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	info, err := os.Stat(path)

	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "file not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to access file", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	if info.IsDir() {
		http.Error(w, "directory listing not allowed", http.StatusForbidden)
		return
	}

	http.ServeFile(w, r, path)
}

func rewriteFile(w http.ResponseWriter, r *http.Request) {
	path, err := getPath(r.PathValue("filepath"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	if err := ensureParentDir(path); err != nil {
		http.Error(w, "failed to create directories", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read request body", http.StatusBadRequest)
		return
	}

	_, statErr := os.Stat(path)

	err = os.WriteFile(path, body, 0644)
	if err != nil {
		http.Error(w, "failed to write file", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	if os.IsNotExist(statErr) {
		w.WriteHeader(http.StatusCreated)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func addToFile(w http.ResponseWriter, r *http.Request) {
	path, err := getPath(r.PathValue("filepath"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	if err := ensureParentDir(path); err != nil {
		http.Error(w, "failed to create directories", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		http.Error(w, "failed to open file", http.StatusInternalServerError)
		log.Println(err)
		return
	}
	defer func() {
		if err := file.Close(); err != nil {
			log.Println(err)
		}
	}()

	_, err = io.Copy(file, r.Body)
	if err != nil {
		http.Error(w, "failed to append to file", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func deleteFile(w http.ResponseWriter, r *http.Request) {
	path, err := getPath(r.PathValue("filepath"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	err = os.Remove(path)
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "file not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to delete file", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func copyToFile(w http.ResponseWriter, r *http.Request) {
	src, err := getPath(r.PathValue("filepath"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	dstHeader := r.Header.Get("Destination")
	if dstHeader == "" {
		http.Error(w, "missing Destination header", http.StatusBadRequest)
		return
	}

	dst, err := getPath(dstHeader)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = copyFile(src, dst)
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "source file not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to copy file", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func moveFile(w http.ResponseWriter, r *http.Request) {
	src, err := getPath(r.PathValue("filepath"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	dstHeader := r.Header.Get("Destination")
	if dstHeader == "" {
		http.Error(w, "missing Destination header", http.StatusBadRequest)
		return
	}

	dst, err := getPath(dstHeader)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := ensureParentDir(dst); err != nil {
		http.Error(w, "failed to create directories", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	err = os.Rename(src, dst)
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "source file not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to move file", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func main() {
	if err := os.MkdirAll(storageRoot, 0755); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/files/{filepath...}", getFile)
	mux.HandleFunc("PUT /api/v1/files/{filepath...}", rewriteFile)
	mux.HandleFunc("POST /api/v1/files/{filepath...}", addToFile)
	mux.HandleFunc("DELETE /api/v1/files/{filepath...}", deleteFile)
	mux.HandleFunc("COPY /api/v1/files/{filepath...}", copyToFile)
	mux.HandleFunc("MOVE /api/v1/files/{filepath...}", moveFile)

	log.Println("Server is running on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
