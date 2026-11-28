package migrations

import (
	"github.com/hackim18/gotix/internal/entity"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(&entity.User{}, &entity.Movie{}, &entity.Schedule{}, &entity.Ticket{}, &entity.Seat{}, &entity.Payment{}); err != nil {
		return err
	}

	// Older databases have a unique index on tickets.seat_id, which stops a seat from being booked again after its
	// ticket is cancelled. AutoMigrate has already added the plain idx_tickets_seat (the foreign key keeps an index),
	// so the unique one can go.
	if db.Migrator().HasIndex(&entity.Ticket{}, "idx_tickets_seat_id") {
		if err := db.Migrator().DropIndex(&entity.Ticket{}, "idx_tickets_seat_id"); err != nil {
			return err
		}
	}
	return nil
}
