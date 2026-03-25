package service

import (
	"testing"

	"github.com/avito-internships/test-backend-1-SwampWood/internal/models"
	"github.com/avito-internships/test-backend-1-SwampWood/internal/repository"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Booking Mock
type MockBookingRepo struct {
	mock.Mock
}

func (m *MockBookingRepo) GetActiveBooking(slotID string) (*models.Booking, error) {
	args := m.Called(slotID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Booking), args.Error(1)
}

func (m *MockBookingRepo) BeginTx() (*sqlx.Tx, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*sqlx.Tx), args.Error(1)
}

func (m *MockBookingRepo) CheckSlotFree(tx *sqlx.Tx, slotID string) error {
	args := m.Called(tx, slotID)
	return args.Error(0)
}

func (m *MockBookingRepo) CreateBooking(tx *sqlx.Tx, booking models.Booking) (models.Booking, error) {
	args := m.Called(tx, booking)
	return args.Get(0).(models.Booking), args.Error(1)
}

func (m *MockBookingRepo) CheckBookingOwnership(tx *sqlx.Tx, bookingID, userID string) error {
	args := m.Called(tx, bookingID, userID)
	return args.Error(0)
}

func (m *MockBookingRepo) CancelBooking(tx *sqlx.Tx, bookingID string) (models.Booking, error) {
	args := m.Called(tx, bookingID)
	return args.Get(0).(models.Booking), args.Error(1)
}

func (m *MockBookingRepo) GetRelevantBookingsByUser(userID string) ([]models.Booking, error) {
	args := m.Called(userID)
	return args.Get(0).([]models.Booking), args.Error(1)
}

func (m *MockBookingRepo) GetBookingsCount() (int, error) {
	args := m.Called()
	return args.Int(0), args.Error(1)
}

func (m *MockBookingRepo) GetBookingsPaginated(pagination models.Pagination) ([]models.Booking, error) {
	args := m.Called(pagination)
	return args.Get(0).([]models.Booking), args.Error(1)
}

// Tests
func TestBookingService_CreateBooking(t *testing.T) {
	tests := []struct {
		name      string
		slotID    string
		userID    string
		setupMock func(*MockBookingRepo)
		wantErr   bool
	}{
		{
			name:   "slot already booked",
			slotID: "slot-1",
			userID: "user-1",
			setupMock: func(m *MockBookingRepo) {
				// Мокаем BeginTx, чтобы он не падал
				m.On("BeginTx").Return(nil, nil).Maybe()
				m.On("CheckSlotFree", mock.Anything, "slot-1").Return(repository.ErrSlotBooked)
			},
			wantErr: true,
		},
		// Тест на успех можешь пропустить или оставить интеграционный
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockBookingRepo)
			tt.setupMock(mockRepo)

			service := NewBookingService(mockRepo)
			_, err := service.CreateBooking(models.Booking{
				SlotId: tt.slotID,
				UserId: tt.userID,
			})

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}
