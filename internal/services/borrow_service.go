package services

import (
	"errors"
	"fmt"
	"log"
	"math"
	"server-go-fiber/internal/constants"
	"server-go-fiber/internal/database"
	"server-go-fiber/internal/errs"
	"server-go-fiber/internal/types"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BorrowService struct {
	DB *gorm.DB
}

func NewBorrowService(db *gorm.DB) *BorrowService {
	return &BorrowService{
		DB: db,
	}
}

func (s *BorrowService) ListBorrowedBooks(params types.ListBorrowParams) ([]types.BorrowResponse, types.Meta, error) {
	params = s.normalizeParams(params)
	log.Printf("params from func normalize: %+v", params)

	baseQuery := s.buildBaseQuery()

	if params.Search != "" {
		baseQuery = s.applySearchFilter(baseQuery, params.Search)
	}

	// total
	total, err := s.getTotalCount(baseQuery)
	if err != nil {
		return nil, types.Meta{}, fmt.Errorf("%w, %v", constants.ErrCountBorrowedBooks, err)
	}

	// paginated data
	borrowedBoks, err := s.getPaginatedData(baseQuery, params, total)
	if err != nil {
		return nil, types.Meta{}, fmt.Errorf("%w, %v", constants.ErrCountBorrowedBooks, err)
	}

	// convert to response
	response := s.mapToResponse(borrowedBoks)

	// build meta
	meta := s.buildMeta(params, total)

	return response, meta, nil
}

func (s *BorrowService) GetBorrowedBooks(userID string) ([]database.BorrowedBook, error) {
	return nil, nil
}

func (s *BorrowService) BorrowBook(bookID, userID uuid.UUID, dueDate string) (*database.Book, error) {
	// validasi request
	if err := s.validateBorrowRequest(bookID, userID); err != nil {
		return nil, err
	}

	// validasi tanggal
	dueDateFinal, err := s.validateDueDate(dueDate)
	if err != nil {
		return nil, err
	}

	// TODO BORROW BOOK
	borrow := &database.BorrowedBook{
		UserID:     userID,
		BookID:     bookID,
		Status:     database.StatusBorrowed,
		DueDate:    dueDateFinal,
		BorrowedAt: time.Now(),
	}

	if err := s.DB.Create(&borrow).Error; err != nil {
		return nil, err
	}

	// update book status
	if err := s.DB.Model(&database.Book{}).Where("id = ?", bookID).Update("status", database.StatusBorrowed).Error; err != nil {
		return nil, err
	}

	return &borrow.Book, nil
}

type ResposeReturnBook struct {
	Book    *database.Book  `json:"book"`
	Overdue ResponseOverdue `json:"overdue"`
}

func (s *BorrowService) ReturnBook(id string) (ResposeReturnBook, error) {
	var book database.Book
	var response ResposeReturnBook
	// 1. Cek jika buku ada
	bookID := uuid.MustParse(id)
	err := s.DB.First(&book, "id = ?", bookID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response, errs.ErrBookNotFound
		}
		return response, err
	}

	// Cek jika status buku terpinjam
	if book.Status != database.StatusBorrowed {
		return response, errs.ErrBookAvailable
	}

	var borrowedBook database.BorrowedBook
	if err := s.DB.Preload("Book").First(&borrowedBook, "book_id = ? AND status = ?", bookID, database.BorrowStatusBorrowed).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response, errs.ErrBookNotBorrowed
		}
		return response, err
	}

	// check if book is overdue
	overdue := s.computeOverdueFine(borrowedBook)

	if overdue.Overdue {
		log.Println("Book is overdue !!!")
	}

	// update borrowed book status and returnedAt
	now := time.Now()
	updatedBorrowedBook := &database.BorrowedBook{
		Status:     database.BorrowStatusReturned,
		ReturnedAt: &now,
	}

	updatedBook := &database.Book{
		Status: database.StatusAvailable,
	}

	// update book status
	if err := s.DB.Model(&database.Book{}).Where("id = ?", bookID).Updates(updatedBook).Error; err != nil {
		log.Println("ERROR UPDATE BOOK STATUS: ", err)
		return response, errs.ErrBookUpdate
	}

	// update borrowedBook
	if err := s.DB.Model(&database.BorrowedBook{}).Where("id = ?", borrowedBook.ID).Updates(updatedBorrowedBook).Error; err != nil {
		return response, errs.ErrBookUpdate
	}

	response = ResposeReturnBook{
		Book:    &book,
		Overdue: overdue,
	}

	return response, nil

	// 2. check book status is borrowed
	// if s.isBookBorrowed(uuid.MustParse(id)) {
	// 	return nil, errors.New("Buku belum dipinjam")
	// }
	// 3. check is borrow overdue
	// var borrowedBook database.BorrowedBook
	// if err := s.DB.Preload("Book").First(&database.BorrowedBook{}, "book_id = ?", id).Error; err != nil {
	// 	if errors.Is(err, gorm.ErrRecordNotFound) {
	// 		return nil, errors.New("Buku belum dipinjam")
	// 	}
	// 	return nil, err
	// }
	// 4. compute fine
	// overDue := s.computeOverdueFine(borrowedBook)
	//
	// log.Println(overDue)
	//
	// x := s.DB.Where("id = ?", borrowedBook.ID)

	// log.Println("X: ", x)
	//
	// book = borrowedBook.Book
	// 3. update book status to available
	// if err := s.DB.Model(&database.Book{}).Where("id = ?", id).Update("status", database.StatusAvailable).Error; err != nil {
	// 	log.Println("failed to update book status to available", err)
	// 	return nil, err
	// }
	// 4. update borrowed status to returned
	// if err := s.DB.Model(&database.BorrowedBook{}).Where("id = ?", borrowedBook.ID).Update("status", database.BorrowStatusReturned).Error; err != nil {
	// 	log.Println("failed to update borrowed status to returned", err)
	// 	return nil, err
	// }

}

func (s *BorrowService) isBookExist(bookID uuid.UUID) bool {
	if bookID == uuid.Nil {
		return true
	}

	var book database.Book
	if err := s.DB.First(&book, "id = ?", bookID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return true
		}
		return false
	}

	return false
}

func (s *BorrowService) isBookBorrowed(bookID uuid.UUID) bool {
	var book database.Book
	if err := s.DB.First(&book, "id = ?", bookID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return true
		}
		return false
	}

	return false
}

func (s *BorrowService) GetStats(search string) (*types.BorrowStats, error) {
	query := s.buildBaseQuery()

	if search == "" {
		query = s.applySearchFilter(query, search)
	}

	stats, err := s.getBorrowStats(query)

	return &stats, err
}

type ResponseOverdue struct {
	Overdue     bool `json:"overdue"`
	OverdueDays int  `json:"overdue_days"`
	FineAmount  int  `json:"fine_amount"`
}

func (s *BorrowService) calculateOverDue(b database.BorrowedBook) (int, int) {
	if b.ReturnedAt != nil {
		return 0, 0
	}

	if time.Now().After(b.DueDate) {
		return 0, 0
	}

	days := int(time.Since(b.DueDate).Hours() / 24)
	fine := days * 1000

	return days, fine
}

func (s *BorrowService) computeOverdueFine(borrowedBook database.BorrowedBook) ResponseOverdue {
	result := ResponseOverdue{
		Overdue:     false,
		OverdueDays: 0,
		FineAmount:  0,
	}

	if borrowedBook.ReturnedAt != nil {
		return result
	}

	if borrowedBook.ReturnedAt == nil && time.Now().After(borrowedBook.DueDate) {
		diff := time.Since(borrowedBook.DueDate)
		days := int(math.Ceil(diff.Hours() / 24))
		result.Overdue = true
		result.OverdueDays = days
		result.FineAmount = days * 500
	}
	return result
}

func (s *BorrowService) validateDueDate(dueDate string) (time.Time, error) {
	var dueDateFinal time.Time
	if dueDate == "" {
		dueDateFinal = time.Now().Add(7 * 24 * time.Hour)
		return dueDateFinal, nil
	}

	dueDateFinal, err := time.Parse("2006-01-02", dueDate)
	if err != nil {
		return time.Time{}, err
	}

	if dueDateFinal.Before(time.Now()) {
		return time.Time{}, errors.New("Tanggal harus lebih besar dari hari ini")
	}

	return dueDateFinal, nil
}

func (s *BorrowService) validateBorrowRequest(bookID, userID uuid.UUID) error {
	var book database.Book
	var user database.User

	// Check if user exist
	if err := s.DB.First(&user, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errs.ErrUserNotFound
		}
		return err
	}

	// Check if book exist and status == "available"
	if err := s.DB.First(&book, "id = ?", bookID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errs.ErrBookNotFound
		}
		return err
	}

	if book.Status != database.StatusAvailable {
		switch book.Status {
		case database.StatusBorrowed:
			return errs.ErrBookBorrowed
		case database.BookStatusReserved:
			return errs.ErrBookReserved
		case database.BookStatusMaintenance:
			return errs.ErrBookMaintenance
		case database.BookStatusLost:
			return errs.ErrBookLost
		default:
			return errors.New("Buku tidak tersedia untuk dipinjam")
		}
	}

	// Cek batas peminjama user
	var borrowCount int64
	s.DB.Model(&database.BorrowedBook{}).
		Where("user_id = ? AND status IN (?)", userID, []string{database.BorrowStatusBorrowed, database.BorrowStatusOverdue}).
		Count(&borrowCount)

	if borrowCount >= 5 { // Maksimal 5 buku
		return errs.ErrBorrowMax

	}

	// Cek jika user memiliki buku yang overdue
	var overdueCount int64
	s.DB.Model(&database.BorrowedBook{}).
		Where("user_id = ? AND status = ?", userID, database.BorrowStatusOverdue).
		Count(&overdueCount)

	if overdueCount > 0 {
		return errs.ErrUserOverDue
	}

	return nil
}

func (s *BorrowService) normalizeParams(params types.ListBorrowParams) types.ListBorrowParams {
	log.Printf("params from func normalize: %+v", params)
	if params.Page < 1 {
		params.Page = constants.DefaultPage
	}

	if params.PageSize < 1 || params.PageSize > constants.MaxPageSize {
		params.PageSize = constants.DefaultPageSize
	}

	if _, exists := constants.AllowedSortColumns[params.SortBy]; !exists {
		params.SortBy = constants.DefaultSortByBorrowed
	}

	params.Order = strings.ToLower(params.Order)
	if params.Order != "asc" && params.Order != "desc" {
		params.Order = constants.DefaultOrder
	}

	return params
}

func (s *BorrowService) buildBaseQuery() *gorm.DB {
	return s.DB.Model(&database.BorrowedBook{}).
		Preload("Book").
		Preload("User").
		Joins("INNER JOIN books ON borrowed_books.book_id = books.id").
		Joins("INNER JOIN users ON borrowed_books.user_id = users.id")
}

func (s *BorrowService) applySearchFilter(query *gorm.DB, search string) *gorm.DB {
	like := "%" + search + "%"
	return query.Where("books.title ILIKE ? OR users.username ILIKE ?", like, like)
}

func (s *BorrowService) getBorrowStats(query *gorm.DB) (types.BorrowStats, error) {
	var stats types.BorrowStats

	err := query.Select(`
		COUNT(*) AS total,
		COUNT(CASE WHEN borrowed_books.status = 'borrowed' THEN 1 END) AS borrowed,
		COUNT(CASE WHEN borrowed_books.status = 'returned' THEN 1 END) AS returned
		`).Scan(&stats).Error

	return stats, err
}

func (s *BorrowService) getTotalCount(query *gorm.DB) (int64, error) {
	var count int64
	err := query.Count(&count).Error
	return count, err
}

func (s *BorrowService) getPaginatedData(query *gorm.DB, params types.ListBorrowParams, total int64) ([]database.BorrowedBook, error) {
	if total == 0 {
		return []database.BorrowedBook{}, nil
	}

	offset := max(0, (params.Page-1)*params.PageSize)

	// Use proper colum mapping for sorting
	sortColumn := constants.AllowedSortColumns[params.SortBy]

	var borrowedBooks []database.BorrowedBook
	err := query.
		Order(sortColumn + " " + params.Order).
		Limit(params.PageSize).
		Offset(offset).
		Find(&borrowedBooks).Error

	return borrowedBooks, err
}

func (s *BorrowService) mapToResponse(bb []database.BorrowedBook) []types.BorrowResponse {
	response := make([]types.BorrowResponse, 0, len(bb))

	for _, book := range bb {
		overdueDays, fineAmount := s.calculateOverDue(book)

		response = append(response, types.BorrowResponse{
			ID:           book.ID,
			BorrowStatus: book.Status,
			BorrowedAt:   book.BorrowedAt,
			ReturnedAt:   book.ReturnedAt,
			OverDueDays:  overdueDays,
			FineAmount:   fineAmount,
			Book: types.BookMini{
				Title:      book.Book.Title,
				Author:     book.Book.Author,
				Status:     book.Book.Status,
				CoverImage: book.Book.Image,
			},
			User: types.UserMini{
				Username: book.User.Username,
				Email:    book.User.Email,
				Role:     book.User.Role,
				Avatar:   book.User.Avatar,
			},
		})
	}

	return response
}

func (s *BorrowService) buildMeta(params types.ListBorrowParams, total int64) types.Meta {
	totalPages := int64(0)
	if params.PageSize > 0 {
		totalPages = (total + int64(params.PageSize) - 1) / int64(params.PageSize)
	}

	return types.Meta{
		Page:       params.Page,
		PageSize:   params.PageSize,
		Total:      total,
		TotalPages: totalPages,
	}
}
