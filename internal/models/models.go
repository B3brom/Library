package models

import (
	"time"
)

type Book struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	ISBN   string `json:"isbn"`
	Year   int    `json:"year"`
	Status string `json:"status"`
}
type User struct {
	ID               string    `json:"id"`
	Name             string    `json:"name"`
	Email            string    `json:"email"`
	RegistrationDate time.Time `json:"registration_date"`
	PasswordHash     string    `json:"-"`
	Role             string    `json:"role"`
}
type Issue struct {
	ID         string     `json:"id"`
	BookID     string     `json:"book_id"`
	UserID     string     `json:"user_id"`
	IssueDate  time.Time  `json:"issue_date"`
	DueDate    time.Time  `json:"due_date"`
	ReturnDate *time.Time `json:"return_date,omitempty"`
}
type CreateBookRequest struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	ISBN   string `json:"isbn"`
	Year   int    `json:"year"`
}
type UpdateBookRequest struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	ISBN   string `json:"isbn"`
	Year   int    `json:"year"`
}
type CreateUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type IssueRequest struct {
	BookID string `json:"book_id"`
	UserID string `json:"user_id"`
}
type ReturnRequest struct {
	IssueID string `json:"issue_id"`
}
type UserBooksResponse struct {
	UserID      string        `json:"user_id"`
	UserName    string        `json:"user_name"`
	BooksOnHand []BookWithDue `json:"books_on_hand"`
}
type BookWithDue struct {
	Book    Book      `json:"book"`
	DueDate time.Time `json:"due_date"`
	IssueID string    `json:"issue_id"`
}
