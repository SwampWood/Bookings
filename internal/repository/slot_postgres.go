package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/avito-internships/test-backend-1-SwampWood/internal/models"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

const (
	uuidExample = "bebebebe-bebe-bebe-bebe-bebebebebebe"
	timeExample = "15:04:05"
)

type SlotPostgres struct {
	db *sqlx.DB
}

func NewSlotPostgres(db *sqlx.DB) *SlotPostgres {
	return &SlotPostgres{db: db}
}

func (repo *SlotPostgres) ensureSlotsExist(roomId string, date time.Time) error {
	// check that room exists
	var roomExists bool
	existsRoomQuery := fmt.Sprintf("SELECT EXISTS(SELECT 1 FROM %s WHERE id = $1)", tableRooms)
	err := repo.db.QueryRowx(existsRoomQuery, roomId).Scan(&roomExists)
	if err != nil {
		return err
	}
	if !roomExists {
		return ErrRoomNotFound
	}

	// get schedule
	var daysOfWeek, startTimeStr, endTimeStr string
	getScheduleQuery := fmt.Sprintf("SELECT days_of_week, start_time, end_time FROM %s WHERE room_id = $1", tableSchedules)
	err = repo.db.QueryRowx(getScheduleQuery, roomId).Scan(&daysOfWeek, &startTimeStr, &endTimeStr)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}

	// check if date is in the days_of_week
	targetDay := int(date.Weekday())
	if targetDay == 0 {
		targetDay = 7
	}
	if !contains(parseSqlArray(daysOfWeek), targetDay) {
		return nil
	}

	// check if slots exist
	var slotsExists bool
	existsSlotsQuery := fmt.Sprintf("SELECT EXISTS(SELECT 1 FROM %s WHERE room_id = $1 AND start_time >= $2 AND end_time < $2 + INTERVAL '1 day')", tableSlots)
	err = repo.db.QueryRowx(existsSlotsQuery, roomId, date).Scan(&slotsExists)
	if err != nil {
		return err
	}
	if slotsExists {
		return nil
	}

	// create slots if not
	startTime, err := parseTime(startTimeStr)
	if err != nil {
		return err
	}
	endTime, err := parseTime(endTimeStr)
	if err != nil {
		return err
	}

	start := time.Date(date.Year(), date.Month(), date.Day(), startTime.Hour(), startTime.Minute(), 0, 0, time.UTC)
	end := time.Date(date.Year(), date.Month(), date.Day(), endTime.Hour(), endTime.Minute(), 0, 0, time.UTC)
	for current := start; current.Add(30*time.Minute).Compare(end) <= 0; current = current.Add(30 * time.Minute) {
		createSlotsQuery := fmt.Sprintf("INSERT INTO %s (id, room_id, start_time, end_time) VALUES ($1, $2, $3, $4)", tableSlots)
		slotUUID := generateSlotID(roomId, current)
		_, err := repo.db.Exec(createSlotsQuery, slotUUID, roomId, current, current.Add(30*time.Minute))
		if err != nil {
			return err
		}
	}
	return nil
}

func contains(days []int, day int) bool {
	for _, d := range days {
		if d == day {
			return true
		}
	}
	return false
}

func parseTime(timeStr string) (time.Time, error) {
	return time.Parse(timeExample, timeStr)
}

func generateSlotID(roomID string, startTime time.Time) string {
	namespace := uuid.MustParse(uuidExample)
	data := roomID + "|" + startTime.Format(time.RFC3339)
	return uuid.NewSHA1(namespace, []byte(data)).String()
}

func (repo *SlotPostgres) GetAllSlots(roomId string, date time.Time) ([]models.Slot, error) {
	err := repo.ensureSlotsExist(roomId, date)
	if err != nil {
		return nil, err
	}

	var slots []models.Slot
	getSlotsQuery := fmt.Sprintf("SELECT s.id, s.room_id, s.start_time, s.end_time, s.created_at FROM %s s LEFT JOIN %s b ON s.id = b.slot_id WHERE ((b.id IS NULL OR b.status = 'canceled') AND room_id = $1 AND s.start_time >= $2 AND s.end_time < $2 + INTERVAL '1 day')", tableSlots, tableBookings)
	err = repo.db.Select(&slots, getSlotsQuery, roomId, date)
	return slots, err
}
