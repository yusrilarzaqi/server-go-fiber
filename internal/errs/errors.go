package errs

import "errors"

var (
	// Borrowed Book Error
	ErrBorrowNotFound  = errors.New("buku pinjaman tidak ditemukan")
	ErrBookNotBorrowed = errors.New("buku tidak sedang dipinjam")
	ErrAlreadyReturned = errors.New("buku sudah dikembalikan")
	ErrBorrowUpdate    = errors.New("gagal memperbarui buku pinjaman")
	ErrBorrowCreate    = errors.New("gagal membuat buku pinjaman")
	ErrBorrowMax       = errors.New("buku pinjaman sudah mencapai batas maksimal")

	// Book Error
	ErrBookNotFound    = errors.New("buku tidak ditemukan")
	ErrBookUpdate      = errors.New("gagal memperbarui buku ")
	ErrBookCreate      = errors.New("gagal membuat buku")
	ErrBookAvailable   = errors.New("buku sedang tersedia")
	ErrBookBorrowed    = errors.New("buku sedang dipinjam")
	ErrBookLost        = errors.New("buku hilang")
	ErrBookReserved    = errors.New("buku sedang direservasi")
	ErrBookMaintenance = errors.New("buku sedang dalam perbaikan")

	// User Error
	ErrUserNotFound = errors.New("user tidak ditemukan")
	ErrUserOverDue  = errors.New("User memiliki buku yang terlambat dikembalikan")

	// Auth Error
	ErrCreateUser      = errors.New("gagal membuat user")
	ErrDuplicateEmail  = errors.New("email sudah terdaftar")
	ErrAuthAccessToken = errors.New("gagal membuat access token")
	ErrAuthRefresh     = errors.New("gagal membuat refresh token")
	ErrAuthRegister    = errors.New("gagal register")
	ErrAuthLogin       = errors.New("gagal login")
	ErrAuthUser        = errors.New("user tidak ditemukan")
	ErrHashPassword    = errors.New("gagal hash password")
	ErrCredentials     = errors.New("invalid credentials")
	ErrUnauthorized    = errors.New("unauthorized")

	// Refresh Token
	ErrRTokenNotFound = errors.New("refresh token not found")
	ErrRTokenInvalid  = errors.New("invalid refresh token")
	ErrRTokenExpired  = errors.New("refresh token expired")
	ErrRTokenRevoked  = errors.New("refresh token revoked")
	ErrRTokenFailed   = errors.New("refresh token failed")

	// General
	ErrDatabase = errors.New("database error")
)
