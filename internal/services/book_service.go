package services

import (
	"errors"
	"log"
	"server-go-fiber/internal/database"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type BookService struct {
	DB *gorm.DB
}

func NewBookService(db *gorm.DB) *BookService {
	return &BookService{
		DB: db,
	}
}

func (s *BookService) ListBooks(page, pageSize int, search, sortBy, orderBy, status string) ([]database.Book, int64, error) {
	var books []database.Book
	var total int64

	offset := max(0, (page-1)*pageSize)

	// whitelist kolom sorting
	allowedSort := map[string]bool{
		"created_at": true,
		"title":      true,
		"author":     true,
	}

	if !allowedSort[sortBy] {
		sortBy = "created_at"
	}

	if orderBy != "asc" && orderBy != "desc" {
		orderBy = "desc"
	}

	query := s.DB.Model(&database.Book{})

	if search != "" {
		like := "%" + search + "%"
		query = query.Where(
			s.DB.Where("title ILIKE ?", like).Or("author ILIKE ?", like),
		)
	}

	if status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fiber.NewError(fiber.StatusInternalServerError, "Failed to count books")
	}

	if err := query.
		Order(sortBy + " " + orderBy).
		Limit(pageSize).
		Offset(offset).
		Find(&books).Error; err != nil {
		return nil, 0, fiber.NewError(fiber.StatusInternalServerError, "Failed to retrieve books")
	}

	return books, total, nil
}

func (s *BookService) GetBookByID(id string) (database.Book, error) {
	var book database.Book

	if err := s.DB.Where("id = ?", id).First(&book).Error; err != nil {
		return database.Book{}, fiber.NewError(fiber.StatusNotFound, "Book not found")
	}

	return book, nil
}

func (s *BookService) CreateBook(title, author, image string) (*database.Book, error) {
	var existingBook database.Book

	// check if book already created
	if err := s.DB.Where("title = ?", title).First(&existingBook).Error; err == nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, "Book already created")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Database error during create book check")
	}

	// Create new book
	book := &database.Book{
		Title:  title,
		Author: author,
		Image:  image,
	}

	// add to database
	if err := s.DB.Create(book).Error; err != nil {
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to create book")
	}

	return book, nil
}

func (s *BookService) UpdateBook(id string, title, author, image string) (*database.Book, error) {
	// check if book exists
	_, err := s.GetBookByID(id)
	if err != nil {
		return nil, err
	}

	updatedBook := &database.Book{
		Title:     title,
		Author:    author,
		Image:     image,
		UpdatedAt: time.Now(),
	}

	// update book
	if err := s.DB.Model(&database.Book{}).Where("id = ?", id).Updates(updatedBook).Error; err != nil {
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to update book")
	}

	return updatedBook, nil
}

func (s *BookService) DeleteBook(id string) error {
	if err := s.DB.Where("id = ?", id).Delete(&database.Book{}).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to delete book")
	}

	return nil
}

type BookStats struct {
	Total     int64 `json:"total"`
	Borrowed  int64 `json:"borrowed"`
	Available int64 `json:"available"`
}

func (s *BookService) GetStats(search string) (*BookStats, error) {
	var stats BookStats

	query := s.DB.Model(&database.Book{})

	if search != "" {
		like := "%" + search + "%"
		query = query.Where(
			s.DB.Where("title ILIKE ?", like).Or("author ILIKE ?", like),
		)
	}

	err := query.
		Select(`
			COUNT(*) AS total,
			COUNT(CASE WHEN status = 'borrowed' THEN 1 END) AS borrowed,
			COUNT(CASE WHEN status = 'available' THEN 1 END) AS available
		`).Scan(&stats).Error

	if err != nil {
		log.Fatalf("Failed to count books: %v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to count books")
	}

	return &stats, nil
}
