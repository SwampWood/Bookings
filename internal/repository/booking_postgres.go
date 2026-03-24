package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/avito-internships/test-backend-1-SwampWood/internal/models"
	"github.com/jmoiron/sqlx"
)

type BookingPostgres struct {
	db *sqlx.DB
}

func NewBookingPostgres(db *sqlx.DB) *BookingPostgres {
	return &BookingPostgres{db: db}
}

func (repo *BookingPostgres) BeginTx() (*sqlx.Tx, error) {
	return repo.db.Beginx()
}

func (repo *BookingPostgres) CheckSlotFree(tx *sqlx.Tx, slotId string) error {
	var startTime time.Time
	getStartQuery := fmt.Sprintf("SELECT start_time FROM %s WHERE id = $1", tableSlots)
	err := tx.QueryRowx(getStartQuery, slotId).Scan(&startTime)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrSlotNotFound
	}
	if err != nil {
		return err
	}

	if startTime.Compare(time.Now()) <= 0 {
		return ErrSlotExpired
	}

	var slotTaken bool
	getBookingQuery := fmt.Sprintf("SELECT EXISTS(SELECT status FROM %s WHERE slot_id = $1 AND status = 'active')", tableBookings)
	err = tx.QueryRowx(getBookingQuery, slotId).Scan(&slotTaken)
	if err != nil {
		return err
	}
	if slotTaken {
		return ErrSlotBooked
	}
	return nil
}

func (repo *BookingPostgres) CreateBooking(tx *sqlx.Tx, input models.Booking) (models.Booking, error) {
	createBookingQuery := fmt.Sprintf(`
		INSERT INTO %s (slot_id, user_id, status)
		VALUES ($1, $2, 'active')
		RETURNING id, slot_id, user_id, status, created_at`, tableBookings)
	var result models.Booking
	err := tx.QueryRowx(createBookingQuery, input.SlotId, input.UserId).StructScan(&result)
	return result, err
}

func (repo *BookingPostgres) CheckBookingOwnership(tx *sqlx.Tx, bookingId, userId string) error {
	bookingOwnershipQuery := fmt.Sprintf("SELECT user_id FROM %s WHERE id = $1", tableBookings)
	var existingUserId string
	err := tx.QueryRowx(bookingOwnershipQuery, bookingId).Scan(&existingUserId)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrBookingNotFound
	}
	if err != nil {
		return err
	}
	if userId != existingUserId {
		return ErrForbidden
	}
	return nil
}

func (repo *BookingPostgres) CancelBooking(tx *sqlx.Tx, bookingId string) (models.Booking, error) {
	createBookingQuery := fmt.Sprintf(`
		UPDATE %s
		SET status = 'cancelled'
		WHERE id = $1
		RETURNING id, slot_id, user_id, status, created_at`, tableBookings)
	var result models.Booking
	err := tx.QueryRowx(createBookingQuery, bookingId).StructScan(&result)
	if errors.Is(err, sql.ErrNoRows) {
		// for idempotency
		getBookingQuery := fmt.Sprintf("SELECT id, slot_id, user_id, status, created_at FROM %s WHERE id = $1", tableBookings)
		err = tx.QueryRowx(getBookingQuery, bookingId).StructScan(&result)
	}
	return result, err
}

func (repo *BookingPostgres) GetRelevantBookingsByUser(userId string) ([]models.Booking, error) {
	getBookingsQuery := fmt.Sprintf(`
		SELECT b.id, b.slot_id, b.user_id, b.status, b.created_at FROM %s b
		JOIN %s s ON b.slot_id = s.id
		WHERE user_id = $1 AND s.start_time >= NOW()
		ORDER BY s.start_time
	`, tableBookings, tableSlots)
	var result []models.Booking
	err := repo.db.Select(&result, getBookingsQuery, userId)
	return result, err
}

func (repo *BookingPostgres) GetBookingsCount() (int, error) {
	getCountQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s", tableBookings)
	var total int
	err := repo.db.QueryRowx(getCountQuery).Scan(&total)
	return total, err
}

func (repo *BookingPostgres) GetBookingsPaginated(pagination models.Pagination) ([]models.Booking, error) {
	getBookingsQuery := fmt.Sprintf(`
		SELECT id, slot_id, user_id, status, created_at FROM %s
		ORDER BY created_at DESC
		LIMIT  $1
		OFFSET $2
	`, tableBookings)
	var result []models.Booking
	err := repo.db.Select(&result, getBookingsQuery, pagination.PageSize, (pagination.Page-1)*pagination.PageSize)
	return result, err
}
