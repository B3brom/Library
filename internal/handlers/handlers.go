package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"Library/internal/auth"
	"Library/internal/models"
	repository "Library/internal/repos"
)
type Handlers struct {
	repo *repository.Repository
}

func NewHandlers(repo *repository.Repository) *Handlers {
	return &Handlers{repo: repo}
}
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func errorJSON(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}
	user, err := h.repo.GetUserByEmail(req.Email)
	if err != nil || user == nil {
		errorJSON(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		errorJSON(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	token, err := auth.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not generate token")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}
func (h *Handlers) CreateBook(w http.ResponseWriter, r *http.Request) {
	var req models.CreateBookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}
	book := models.Book{
		ID:     uuid.New().String(),
		Title:  req.Title,
		Author: req.Author,
		ISBN:   req.ISBN,
		Year:   req.Year,
		Status: "Available",
	}
	if err := h.repo.CreateBook(book); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			errorJSON(w, http.StatusConflict, "book with this ISBN already exists")
			return
		}
		errorJSON(w, http.StatusInternalServerError, "failed to create book")
		return
	}
	writeJSON(w, http.StatusCreated, book)
}
func (h *Handlers) ListBooks(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")
	author := r.URL.Query().Get("author")
	status := r.URL.Query().Get("status")
	limit := 10
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
		limit = l
	}
	offset := 0
	if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
		offset = o
	}
	if status != "" && status != "Available" && status != "Issued" {
		errorJSON(w, http.StatusBadRequest, "status must be Available or Issued")
		return
	}
	books, err := h.repo.GetBooks(limit, offset, author, status)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to fetch books")
		return
	}
	writeJSON(w, http.StatusOK, books)
}
func (h *Handlers) GetBookByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/books/")
	if id == "" {
		errorJSON(w, http.StatusBadRequest, "missing book id")
		return
	}
	book, err := h.repo.GetBookByID(id)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "database error")
		return
	}
	if book == nil {
		errorJSON(w, http.StatusNotFound, "book not found")
		return
	}
	writeJSON(w, http.StatusOK, book)
}
func (h *Handlers) UpdateBook(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/books/")
	if id == "" {
		errorJSON(w, http.StatusBadRequest, "missing book id")
		return
	}
	var req models.UpdateBookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}
	existing, err := h.repo.GetBookByID(id)
	if err != nil || existing == nil {
		errorJSON(w, http.StatusNotFound, "book not found")
		return
	}
	existing.Title = req.Title
	existing.Author = req.Author
	existing.ISBN = req.ISBN
	existing.Year = req.Year

	if err := h.repo.UpdateBook(*existing); err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to update book")
		return
	}
	writeJSON(w, http.StatusOK, existing)
}
func (h *Handlers) RegisterUser(w http.ResponseWriter, r *http.Request) {
	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost) //хэшируем потому что это круто
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to hash password")
		return
	}
	user := models.User{
		ID:               uuid.New().String(),
		Name:             req.Name,
		Email:            req.Email,
		RegistrationDate: time.Now(),
		PasswordHash:     string(hashed),
		Role:             "user",
	}
	if err := h.repo.CreateUser(user); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			errorJSON(w, http.StatusConflict, "user with this email already exists")
			return
		}
		errorJSON(w, http.StatusInternalServerError, "failed to create user")
		return
	}
	user.PasswordHash = ""
	writeJSON(w, http.StatusCreated, user)
}
func (h *Handlers) GetUserBooks(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		errorJSON(w, http.StatusBadRequest, "invalid user id")
		return
	}
	userID := parts[2]
	user, err := h.repo.GetUserByID(userID)
	if err != nil || user == nil {
		errorJSON(w, http.StatusNotFound, "user not found")
		return
	}
	booksOnHand, err := h.repo.GetBooksOnHand(userID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to fetch books")
		return
	}
	resp := models.UserBooksResponse{
		UserID:      user.ID,
		UserName:    user.Name,
		BooksOnHand: booksOnHand,
	}
	writeJSON(w, http.StatusOK, resp)
}
func (h *Handlers) IssueBook(w http.ResponseWriter, r *http.Request) {
	var req models.IssueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}
	book, err := h.repo.GetBookByID(req.BookID)
	if err != nil || book == nil {
		errorJSON(w, http.StatusNotFound, "book not found")
		return
	}
	if book.Status != "Available" {
		errorJSON(w, http.StatusConflict, "book is not available")
		return
	}
	user, err := h.repo.GetUserByID(req.UserID)
	if err != nil || user == nil {
		errorJSON(w, http.StatusNotFound, "user not found")
		return
	}
	issue := models.Issue{
		ID:        uuid.New().String(),
		BookID:    req.BookID,
		UserID:    req.UserID,
		IssueDate: time.Now(),
		DueDate:   time.Now().AddDate(0, 0, 14),
	}
	if err := h.repo.CreateIssue(issue); err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to create issue")
		return
	}
	if err := h.repo.UpdateBookStatus(req.BookID, "Issued"); err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to update book status")
		return
	}
	writeJSON(w, http.StatusCreated, issue)
}
func (h *Handlers) ReturnBook(w http.ResponseWriter, r *http.Request) {
	var req models.ReturnRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}
	issue, err := h.repo.GetIssueByID(req.IssueID)
	if err != nil || issue == nil {
		errorJSON(w, http.StatusNotFound, "issue not found")
		return
	}
	if issue.ReturnDate != nil {
		errorJSON(w, http.StatusConflict, "book already returned")
		return
	}
	now := time.Now()
	if err := h.repo.UpdateIssueReturnDate(req.IssueID, now); err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to update return date")
		return
	}
	if err := h.repo.UpdateBookStatus(issue.BookID, "Available"); err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to update book status")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "book returned successfully"})
}