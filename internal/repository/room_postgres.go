package repository

import (
	"fmt"

	"github.com/avito-internships/test-backend-1-SwampWood/internal/models"
	"github.com/jmoiron/sqlx"
)

type RoomPostgres struct {
	db *sqlx.DB
}

func NewRoomPostgres(db *sqlx.DB) *RoomPostgres {
	return &RoomPostgres{db: db}
}

func (repo *RoomPostgres) Create(room models.Room) (int, error) {
	createRoomQuery := fmt.Sprintf("INSERT INTO %s (name, description, capacity) VALUES ($1, $2, $3) RETURNING id", tableRooms)
	row := repo.db.QueryRow(createRoomQuery, room.Name, room.Description, room.Capacity)
	var id int
	if err := row.Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

func (repo *RoomPostgres) GetAll() ([]models.Room, error) {
	var rooms []models.Room
	getRoomsQuery := fmt.Sprintf("SELECT id, name, description, capacity, created_at FROM %s", tableRooms)
	err := repo.db.Select(&rooms, getRoomsQuery)
	return rooms, err
}
