package repository

import (
	"database/sql"
	"time"

	"Library/internal/models"
)
type Repository struct {
	db *sql.DB
}
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}
func (r *Repository) CreateBook(book models.Book) error {
	query := `INSERT INTO books (id, title, author, isbn, year, status) VALUES (?, ?, ?, ?, ?, ?)`
	_, err := r.db.Exec(query, book.ID, book.Title, book.Author, book.ISBN, book.Year, book.Status)
	return err
}
func (r *Repository) GetBookByID(id string) (*models.Book, error) {
	var book models.Book
	query := `SELECT id, title, author, isbn, year, status FROM books WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(&book.ID, &book.Title, &book.Author, &book.ISBN, &book.Year, &book.Status)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &book, err
}
func (r *Repository) GetBooks(limit, offset int, author, status string) ([]models.Book, error) {
	query := `SELECT id, title, author, isbn, year, status FROM books WHERE 1=1`
	args := []interface{}{}
	if author != "" {
		query += " AND author LIKE ?"
		args = append(args, "%"+author+"%")
	}
	if status != "" {
		query += " AND status = ?"
		args = append(args, status)
	}
	query += " LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []models.Book
	for rows.Next() {
		var b models.Book
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.Year, &b.Status); err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	return books, nil
}
func (r *Repository) UpdateBook(book models.Book) error {
	query := `UPDATE books SET title = ?, author = ?, isbn = ?, year = ? WHERE id = ?`
	_, err := r.db.Exec(query, book.Title, book.Author, book.ISBN, book.Year, book.ID)
	return err
}

func (r *Repository) UpdateBookStatus(id, status string) error {
	query := `UPDATE books SET status = ? WHERE id = ?`
	_, err := r.db.Exec(query, status, id)
	return err
}
func (r *Repository) CreateUser(user models.User) error {
	query := `INSERT INTO users (id, name, email, registration_date, password_hash, role) VALUES (?, ?, ?, ?, ?, ?)`
	_, err := r.db.Exec(query, user.ID, user.Name, user.Email, user.RegistrationDate.Format(time.RFC3339), user.PasswordHash, user.Role)
	return err
}
func (r *Repository) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	var regDate string
	query := `SELECT id, name, email, registration_date, password_hash, role FROM users WHERE email = ?`
	err := r.db.QueryRow(query, email).Scan(&user.ID, &user.Name, &user.Email, &regDate, &user.PasswordHash, &user.Role)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	user.RegistrationDate, _ = time.Parse(time.RFC3339, regDate)
	return &user, nil
}
func (r *Repository) GetUserByID(id string) (*models.User, error) {
	var user models.User
	var regDate string
	query := `SELECT id, name, email, registration_date, password_hash, role FROM users WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(&user.ID, &user.Name, &user.Email, &regDate, &user.PasswordHash, &user.Role)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	user.RegistrationDate, _ = time.Parse(time.RFC3339, regDate)
	return &user, nil
}
func (r *Repository) CreateIssue(issue models.Issue) error {
	query := `INSERT INTO issues (id, book_id, user_id, issue_date, due_date, return_date) VALUES (?, ?, ?, ?, ?, ?)`
	_, err := r.db.Exec(query, issue.ID, issue.BookID, issue.UserID, issue.IssueDate.Format(time.RFC3339), issue.DueDate.Format(time.RFC3339), nil)
	return err
}
func (r *Repository) GetActiveIssueByBookID(bookID string) (*models.Issue, error) {
	var issue models.Issue
	var issueDate, dueDate string
	var returnDate sql.NullString
	query := `SELECT id, book_id, user_id, issue_date, due_date, return_date FROM issues WHERE book_id = ? AND return_date IS NULL LIMIT 1`
	err := r.db.QueryRow(query, bookID).Scan(&issue.ID, &issue.BookID, &issue.UserID, &issueDate, &dueDate, &returnDate)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	issue.IssueDate, _ = time.Parse(time.RFC3339, issueDate)
	issue.DueDate, _ = time.Parse(time.RFC3339, dueDate)
	if returnDate.Valid {
		t, _ := time.Parse(time.RFC3339, returnDate.String)
		issue.ReturnDate = &t
	}
	return &issue, nil
}
func (r *Repository) GetIssueByID(id string) (*models.Issue, error) {
	var issue models.Issue
	var issueDate, dueDate string
	var returnDate sql.NullString
	query := `SELECT id, book_id, user_id, issue_date, due_date, return_date FROM issues WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(&issue.ID, &issue.BookID, &issue.UserID, &issueDate, &dueDate, &returnDate)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	issue.IssueDate, _ = time.Parse(time.RFC3339, issueDate)
	issue.DueDate, _ = time.Parse(time.RFC3339, dueDate)
	if returnDate.Valid {
		t, _ := time.Parse(time.RFC3339, returnDate.String)
		issue.ReturnDate = &t
	}
	return &issue, nil
}
func (r *Repository) UpdateIssueReturnDate(issueID string, returnDate time.Time) error {
	query := `UPDATE issues SET return_date = ? WHERE id = ?`
	_, err := r.db.Exec(query, returnDate.Format(time.RFC3339), issueID)
	return err
}
func (r *Repository) GetBooksOnHand(userID string) ([]models.BookWithDue, error) {
	query := `
        SELECT b.id, b.title, b.author, b.isbn, b.year, b.status, i.due_date, i.id
        FROM issues i
        JOIN books b ON i.book_id = b.id
        WHERE i.user_id = ? AND i.return_date IS NULL
    `
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []models.BookWithDue
	for rows.Next() {
		var b models.Book
		var dueDateStr string
		var issueID string
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.Year, &b.Status, &dueDateStr, &issueID); err != nil {
			return nil, err
		}
		dueDate, _ := time.Parse(time.RFC3339, dueDateStr)
		result = append(result, models.BookWithDue{
			Book:    b,
			DueDate: dueDate,
			IssueID: issueID,
		})
	}
	return result, nil
}
