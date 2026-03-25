package service

import (
	"testing"

	"github.com/avito-internships/test-backend-1-SwampWood/internal/models"
	"github.com/stretchr/testify/assert"
)

type mockScheduleRepo struct {
	createFunc func(roomID string, schedule models.Schedule) (models.Schedule, error)
}

func (m *mockScheduleRepo) CreateSchedule(roomID string, schedule models.Schedule) (models.Schedule, error) {
	if m.createFunc != nil {
		return m.createFunc(roomID, schedule)
	}
	return schedule, nil
}

func TestScheduleService_CreateSchedule(t *testing.T) {
	tests := []struct {
		name      string
		roomID    string
		schedule  models.Schedule
		repoError error
		wantErr   bool
	}{
		{
			name:   "valid schedule",
			roomID: "room-123",
			schedule: models.Schedule{
				DaysOfWeek: []int{1, 2, 3},
				StartTime:  "09:00",
				EndTime:    "17:00",
			},
			repoError: nil,
			wantErr:   false,
		},
		{
			name:   "repo returns error",
			roomID: "room-123",
			schedule: models.Schedule{
				DaysOfWeek: []int{1, 2, 3},
				StartTime:  "09:00",
				EndTime:    "17:00",
			},
			repoError: assert.AnError,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockScheduleRepo{
				createFunc: func(roomID string, schedule models.Schedule) (models.Schedule, error) {
					assert.Equal(t, tt.roomID, roomID)
					if tt.repoError != nil {
						return models.Schedule{}, tt.repoError
					}
					schedule.Id = "generated-id"
					return schedule, nil
				},
			}

			service := NewScheduleService(repo)
			result, err := service.CreateSchedule(tt.roomID, tt.schedule)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, "generated-id", result.Id)
				assert.Equal(t, tt.schedule.DaysOfWeek, result.DaysOfWeek)
				assert.Equal(t, tt.schedule.StartTime, result.StartTime)
				assert.Equal(t, tt.schedule.EndTime, result.EndTime)
			}
		})
	}
}
