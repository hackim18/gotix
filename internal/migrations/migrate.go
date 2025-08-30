package migrations

import (
	"gotix/internal/entity"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&entity.User{}, &entity.Movie{}, &entity.Schedule{}, &entity.Ticket{}, &entity.Seat{}, &entity.Payment{})
}
