package repository

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/avito-internships/test-backend-1-SwampWood/internal/models"
	"github.com/jmoiron/sqlx"
)

type SchedulePostgres struct {
	db *sqlx.DB
}

func NewSchedulePostgres(db *sqlx.DB) *SchedulePostgres {
	return &SchedulePostgres{db: db}
}

func (repo *SchedulePostgres) CreateSchedule(roomId string, schedule models.Schedule) (models.Schedule, error) {
	createScheduleQuery := fmt.Sprintf("INSERT INTO %s (room_id, days_of_week, start_time, end_time) VALUES ($1, $2, $3, $4) RETURNING id, room_id, days_of_week, start_time, end_time, created_at", tableSchedules)
	var result models.Schedule
	row := repo.db.QueryRow(createScheduleQuery, roomId, schedule.DaysOfWeek, schedule.StartTime, schedule.EndTime)
	var days string
	if err := row.Scan(&result.Id, &result.RoomId, &days, &result.StartTime, &result.EndTime, &result.CreatedAt); err != nil {
		return result, err
	}

	result.DaysOfWeek = parseSqlArray(days)
	return result, nil
}

func parseSqlArray(sqlArray string) []int {
	sqlArray = sqlArray[1 : len(sqlArray)-1]
	parts := strings.Split(sqlArray, ",")
	result := make([]int, len(parts))
	for i, elem := range parts {
		result[i], _ = strconv.Atoi(elem)
	}
	return result
}
