package constants

import "errors"

var (
	AllowedSortColumns = map[string]string{
		"borrowed_at": "borrowed_books.borrowed_at",
		"title":       "books.title",
		"username":    "users.username",
		"due_date":    "borrowed_books.due_date",
	}

	ErrCountBorrowedBooks  = errors.New("failed to count borrowed books")
	ErrFetchBorrowedBooks  = errors.New("failed to fetch borrowed books")
	ErrInvalidSearchResult = errors.New("invalid search result")
)
