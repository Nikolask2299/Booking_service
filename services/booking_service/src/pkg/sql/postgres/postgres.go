package postgres

import (
	"booking_service/src/internal/models"
	"booking_service/src/pkg/config"
	"fmt"
	"time"

	_ "github.com/lib/pq"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Postgres struct {
	db *gorm.DB
}

func NewPostgresGorm(config config.ConfigPostgres) (*Postgres, error) {
	psqlInfo := fmt.Sprintf("user=%s password=%s dbname=%s host=%s port=%s sslmode=disable", config.User, config.Password, config.DBName, config.Host, config.Port)
	gormDB, err := gorm.Open(postgres.Open(psqlInfo), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return &Postgres{db: gormDB}, nil
}

func (p *Postgres) SavePassword(userId string, password string) error {
	if err := p.db.Create(&models.Password{Id: userId, Password: password}).Error; err != nil {
		return err
	}

	return nil
}

func (p *Postgres) GetUserEmail(email string) (*models.User, error) {
	var user models.User
	if err := p.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (p *Postgres) GetUserPassword(userId string) (string, error) {
	var password models.Password
	if err := p.db.Where("id = ?", userId).First(&password).Error; err != nil {
		return "", err
	}
	
	return password.Password, nil
}

func (p *Postgres) SaveUser(user *models.User) error {
	if err := p.db.Create(user).Error; err != nil {
		return err
	}
	
	return nil
}

func (p *Postgres) SaveRoom(room *models.Room) error {
	if err := p.db.Create(room).Error; err != nil {
		return err
	}

	return nil
}

func (p *Postgres) ListRooms() (*[]models.Room, error) {
	var rooms []models.Room
	if err := p.db.Find(&rooms).Error; err != nil {
		return nil, err
	}

	return &rooms, nil
}

func (p *Postgres) GetRoom(roomId string) (*models.Room, error) {
	var room models.Room
	if err := p.db.Where("id = ?", roomId).First(&room).Error; err != nil {
		return nil, err
	}

	return &room, nil
}

func (p *Postgres) GetShedule(sheduleId string) (*models.Schedule, error) {
	var schedule models.Schedule
	if err := p.db.Where("id = ?", sheduleId).First(&schedule).Error; err != nil {
		return nil, err
	}

	return &schedule, nil
}

func (p *Postgres) GetSheduleRoom(roomId string) (*models.Schedule, error) {
	var schedule models.Schedule
	if err := p.db.Where("room_id = ?", roomId).First(&schedule).Error; err != nil {
		return nil, err
	}

	return &schedule, nil
}

func (p *Postgres) SaveShedule(schedule *models.Schedule) error {
	if err := p.db.Create(schedule).Error; err != nil {
		return err
	}
	return nil
}

func (p *Postgres) SaveSlot(slot *models.Slot) error {
	if err := p.db.Create(slot).Error; err != nil {
		return err
	}
	return nil
}

func (p *Postgres) GetSlot(slotId string) (*models.Slot, error) {
	var slot models.Slot
	if err := p.db.Where("id = ?", slotId).First(&slot).Error; err != nil {
		return nil, err
	}
	return &slot, nil
}

func (p *Postgres) SaveListSlots(slots *[]models.Slot) error {
	if err := p.db.Create(slots).Error; err != nil {
		return err
	}
	return nil
}

func (p *Postgres) ListSlots(roomId string, dateTimeStart time.Time, dateTimeEnd time.Time) (*[]models.Slot, error) {
	var slots []models.Slot
	if err := p.db.Where("room_id = ? AND start >= ? AND \"end\" <= ?", roomId, dateTimeStart, dateTimeEnd).Find(&slots).Error; err != nil {
		return nil, err
	}
	return &slots, nil
}

func (p *Postgres) ListSlotsNotBooked(roomId string, dateTimeStart time.Time, dateTimeEnd time.Time) (*[]models.Slot, error) {
	var slots []models.Slot

	err := p.db.Table("slots").
        Where("room_id = ?", roomId).
        Where("start >= ?", dateTimeStart).
        Where("\"end\" <= ?", dateTimeEnd).
        Where("NOT EXISTS (SELECT 1 FROM bookings WHERE bookings.slot_id = slots.id AND bookings.status = 'active')").
        Find(&slots).Error
	
	if err != nil {
		return nil, err
	}

	return &slots, nil
}

func (p *Postgres) GetBookingSlot(slotID string) (*models.Booking, error) {
	var booking models.Booking
	if err := p.db.Where("slot_id = ? AND status = 'active'", slotID).First(&booking).Error; err != nil {
		return nil, err
	}

	return &booking, nil
}

func (p *Postgres) CreateBooking(booking *models.Booking) error {
	if err := p.db.Create(booking).Error; err != nil {
		return err
	}
	return nil
}

func (p *Postgres) GetListBookingsPagination(page int, size int) (*[]models.Booking, error) {
	var bookings []models.Booking
	if err := p.db.Offset((page - 1) * size).Limit(size).Find(&bookings).Error; err != nil {
		return nil, err
	}

	return &bookings, nil
}

func (p *Postgres) GetListBookingUser(userId string) (*[]models.Booking, error) {
	var bookings []models.Booking
	if err := p.db.Where("user_id = ?", userId).Find(&bookings).Error; err != nil {
		return nil, err
	}

	return &bookings, nil
}

func (p *Postgres) GetBooking(bookingId string) (*models.Booking, error) {
	var booking models.Booking
	if err := p.db.Where("id = ?", bookingId).First(&booking).Error; err != nil {
		return nil, err
	}
	
	return &booking, nil
}

func (p *Postgres) UpdateBooking(booking *models.Booking) error {

	if err := p.db.Save(booking).Error; err != nil {
		return err
	}

	return nil
}