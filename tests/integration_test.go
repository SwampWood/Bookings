//go:build integration

package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/avito-internships/test-backend-1-SwampWood/internal/handler"
	"github.com/avito-internships/test-backend-1-SwampWood/internal/models"
	"github.com/avito-internships/test-backend-1-SwampWood/internal/repository"
	"github.com/avito-internships/test-backend-1-SwampWood/internal/service"
)

var testDB *sqlx.DB
var testRouter *gin.Engine

func TestMain(m *testing.M) {
	ctx := context.Background()
	postgresContainer, err := postgres.Run(ctx,
		"postgres:15-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("testuser"),
		postgres.WithPassword("testpass"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		panic(err)
	}
	defer postgresContainer.Terminate(ctx)

	connStr, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		panic(err)
	}

	testDB, err = sqlx.Connect("pgx", connStr)
	if err != nil {
		panic(err)
	}
	defer testDB.Close()

	// migrations
	migrationFiles := []string{
		"../migrations/000001_init.up.sql",
	}

	for _, file := range migrationFiles {
		sqlBytes, err := os.ReadFile(file)
		if err != nil {
			panic(err)
		}

		_, err = testDB.Exec(string(sqlBytes))
		if err != nil {
			panic(fmt.Sprintf("migration failed on %s: %v", file, err))
		}
	}

	testRouter = setupTestRouter(testDB)

	m.Run()
}

func setupTestRouter(db *sqlx.DB) *gin.Engine {
	repo := repository.NewRepository(db)
	services := service.NewService(repo, "test-secret-key")
	h := handler.NewHandler(services)

	return h.InitRoutes()
}

func TestFullFlow_CreateRoomAndScheduleAndBooking(t *testing.T) {
	adminToken := getToken(t, "admin")
	room := createRoom(t, adminToken, "Test Room", "Description", 10)
	createSchedule(t, adminToken, room.Id, []int{1, 2, 3, 4, 5, 6, 7}, "09:00", "17:00")

	userToken := getToken(t, "user")
	tomorrow := time.Now().Add(24 * time.Hour).Format("2006-01-02")
	slots := getSlots(t, userToken, room.Id, tomorrow)
	require.NotEmpty(t, slots, "No slots generated")
	slotId := slots[0].Id

	booking := createBooking(t, userToken, slotId)

	assert.NotEmpty(t, booking.Id)
	assert.Equal(t, "active", booking.Status)
}

func TestFullFlow_CancelBooking(t *testing.T) {
	adminToken := getToken(t, "admin")
	room := createRoom(t, adminToken, "Test Room", "Description", 10)
	createSchedule(t, adminToken, room.Id, []int{1, 2, 3, 4, 5}, "09:00", "17:00")

	userToken := getToken(t, "user")
	tomorrow := time.Now().Add(24 * time.Hour).Format("2006-01-02")
	slots := getSlots(t, userToken, room.Id, tomorrow)
	require.NotEmpty(t, slots)
	slotId := slots[0].Id

	booking := createBooking(t, userToken, slotId)
	bookingId := booking.Id

	cancelBooking(t, userToken, bookingId)

	cancelledBooking := getBooking(t, userToken, bookingId)
	assert.Equal(t, "cancelled", cancelledBooking["status"])
}

func TestCreateBooking_OnAlreadyBookedSlot(t *testing.T) {
	adminToken := getToken(t, "admin")
	userToken := getToken(t, "user")

	room := createRoom(t, adminToken, "Test Room", "", 10)

	days := []int{1, 2, 3, 4, 5, 6, 7}
	createSchedule(t, adminToken, room.Id, days, "09:00", "17:00")

	tomorrow := time.Now().Add(24 * time.Hour).Format("2006-01-02")
	slots := getSlots(t, userToken, room.Id, tomorrow)
	require.NotEmpty(t, slots, "No slots generated")
	slotID := slots[0].Id

	booking1 := createBooking(t, userToken, slotID)
	require.Equal(t, "active", booking1.Status)

	secondBooking, err := attemptCreateBooking(t, userToken, slotID)
	assert.Error(t, err)
	assert.Nil(t, secondBooking)
}

// --- Вспомогательные функции ---

func getToken(t *testing.T, role string) string {
	body := map[string]string{"role": role}
	jsonBody, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/dummyLogin", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	return resp["token"]
}

func createRoom(t *testing.T, token, name, description string, capacity int) models.Room {
	body := map[string]interface{}{
		"name":        name,
		"description": description,
		"capacity":    capacity,
	}
	jsonBody, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/rooms/create", bytes.NewBuffer(jsonBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp struct {
		Room models.Room `json:"room"`
	}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	return resp.Room
}

func createSchedule(t *testing.T, token, roomId string, days []int, startTime, endTime string) models.Schedule {
	body := map[string]any{
		"daysOfWeek": days,
		"startTime":  startTime,
		"endTime":    endTime,
	}
	jsonBody, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", fmt.Sprintf("/rooms/%s/schedule/create", roomId), bytes.NewBuffer(jsonBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp struct {
		Schedule models.Schedule `json:"schedule"`
	}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	return resp.Schedule
}

func getSlots(t *testing.T, token, roomId, date string) []models.Slot {
	req := httptest.NewRequest("GET", fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomId, date), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp struct {
		Slots []models.Slot `json:"slots"`
	}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	return resp.Slots
}

func createBooking(t *testing.T, token, slotId string) models.Booking {
	body := map[string]interface{}{"slotId": slotId}
	jsonBody, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/bookings/create", bytes.NewBuffer(jsonBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp struct {
		Booking models.Booking `json:"booking"`
	}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	return resp.Booking
}

func attemptCreateBooking(t *testing.T, token, slotID string) (*models.Booking, error) {
	body := map[string]string{"slotId": slotID}
	jsonBody, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/bookings/create", bytes.NewBuffer(jsonBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		return nil, fmt.Errorf("unexpected status code: %d", w.Code)
	}

	var resp struct {
		Booking models.Booking `json:"booking"`
	}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	if err != nil {
		return nil, err
	}
	return &resp.Booking, nil
}

func cancelBooking(t *testing.T, token, bookingId string) {
	req := httptest.NewRequest("POST", fmt.Sprintf("/bookings/%s/cancel", bookingId), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func getBooking(t *testing.T, token, bookingId string) map[string]any {
	var status string
	err := testDB.Get(&status, "SELECT status FROM bookings WHERE Id = $1", bookingId)
	require.NoError(t, err)
	return map[string]any{"status": status}
}
