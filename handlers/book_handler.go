package handlers

import (
	"book_list/database"
	"book_list/models"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gorilla/mux"
)

// Folder upload
const uploadDir = "./uploads"

// generate nama file unik
func generateFileName(ext string) string {
	files, _ := os.ReadDir(uploadDir)
	return fmt.Sprintf("%d%s", len(files)+1, ext)
}

// ==================================
// GET ALL BOOKS
// ==================================
func GetBooks(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query("SELECT id, title, author, description, photo, pdf FROM books")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var books []models.Book
	for rows.Next() {
		var b models.Book
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.Description, &b.Photo, &b.PDF); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		books = append(books, b)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(books)
}

// ==================================
// GET BOOK BY ID
// ==================================
func GetBook(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]

	var b models.Book
	err := database.DB.QueryRow("SELECT id, title, author, description, photo, pdf FROM books WHERE id = ?", id).
		Scan(&b.ID, &b.Title, &b.Author, &b.Description, &b.Photo, &b.PDF)

	if err == sql.ErrNoRows {
		http.Error(w, "Book not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(b)
}

// ==================================
// CREATE BOOK (image + pdf)
// ==================================
func CreateBook(w http.ResponseWriter, r *http.Request) {
	title := r.FormValue("title")
	author := r.FormValue("author")
	description := r.FormValue("description")

	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		os.Mkdir(uploadDir, os.ModePerm)
	}

	var photoPath, pdfPath string

	// Upload image
	file, handler, err := r.FormFile("photo")
	if err == nil {
		defer file.Close()
		ext := filepath.Ext(handler.Filename)
		if ext == ".jpg" || ext == ".jpeg" || ext == ".png" {
			fileName := generateFileName(ext)
			dst, _ := os.Create(filepath.Join(uploadDir, fileName))
			defer dst.Close()
			io.Copy(dst, file)
			photoPath = filepath.Join(uploadDir, fileName)
		}
	}

	// Upload PDF
	pdf, pdfHandler, err := r.FormFile("pdf")
	if err == nil {
		defer pdf.Close()
		ext := filepath.Ext(pdfHandler.Filename)
		if ext == ".pdf" {
			fileName := generateFileName(ext)
			dst, _ := os.Create(filepath.Join(uploadDir, fileName))
			defer dst.Close()
			io.Copy(dst, pdf)
			pdfPath = filepath.Join(uploadDir, fileName)
		}
	}

	_, err = database.DB.Exec("INSERT INTO books (title, author, description, photo, pdf) VALUES (?, ?, ?, ?, ?)",
		title, author, description, photoPath, pdfPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Book created successfully"})
}

// ==================================
// UPDATE BOOK
// ==================================
func UpdateBook(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]

	title := r.FormValue("title")
	author := r.FormValue("author")
	description := r.FormValue("description")

	// Cek existing file
	var oldPhoto, oldPDF string
	err := database.DB.QueryRow("SELECT photo, pdf FROM books WHERE id=?", id).Scan(&oldPhoto, &oldPDF)
	if err == sql.ErrNoRows {
		http.Error(w, "Book not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	newPhoto := oldPhoto
	newPDF := oldPDF

	// Upload image baru
	file, handler, err := r.FormFile("photo")
	if err == nil {
		defer file.Close()
		if oldPhoto != "" {
			os.Remove(oldPhoto)
		}
		ext := filepath.Ext(handler.Filename)
		if ext == ".jpg" || ext == ".jpeg" || ext == ".png" {
			fileName := generateFileName(ext)
			dst, _ := os.Create(filepath.Join(uploadDir, fileName))
			defer dst.Close()
			io.Copy(dst, file)
			newPhoto = filepath.Join(uploadDir, fileName)
		}
	}

	// Upload PDF baru
	pdf, pdfHandler, err := r.FormFile("pdf")
	if err == nil {
		defer pdf.Close()
		if oldPDF != "" {
			os.Remove(oldPDF)
		}
		ext := filepath.Ext(pdfHandler.Filename)
		if ext == ".pdf" {
			fileName := generateFileName(ext)
			dst, _ := os.Create(filepath.Join(uploadDir, fileName))
			defer dst.Close()
			io.Copy(dst, pdf)
			newPDF = filepath.Join(uploadDir, fileName)
		}
	}

	_, err = database.DB.Exec("UPDATE books SET title=?, author=?, description=?, photo=?, pdf=? WHERE id=?",
		title, author, description, newPhoto, newPDF, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Book updated successfully"})
}

// ==================================
// DELETE BOOK
// ==================================
func DeleteBook(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]

	var photoPath, pdfPath string
	err := database.DB.QueryRow("SELECT photo, pdf FROM books WHERE id=?", id).Scan(&photoPath, &pdfPath)
	if err == sql.ErrNoRows {
		http.Error(w, "Book not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_, err = database.DB.Exec("DELETE FROM books WHERE id=?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if photoPath != "" {
		os.Remove(photoPath)
	}
	if pdfPath != "" {
		os.Remove(pdfPath)
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Book deleted successfully"})
}
