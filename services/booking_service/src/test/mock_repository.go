package test

import (
	"booking_service/src/internal/models"
	"errors"
	"sync"
	"time"
)

type MockPostgres struct {
	mu        sync.RWMutex
	users     map[string]*models.User
	passwords map[string]string
	rooms     map[string]*models.Room
	schedules map[string]*models.Schedule
	slots     map[string]*models.Slot
	bookings  map[string]*models.Booking
}

func NewMockPostgres() *MockPostgres {
	return &MockPostgres{
		users:     make(map[string]*models.User),
		passwords: make(map[string]string),
		rooms:     make(map[string]*models.Room),
		schedules: make(map[string]*models.Schedule),
		slots:     make(map[string]*models.Slot),
		bookings:  make(map[string]*models.Booking),
	}
}

// SavePassword имитирует сохранение пароля
func (m *MockPostgres) SavePassword(userId string, password string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.passwords[userId] = password
	return nil
}

// GetUserEmail ищет пользователя по email
func (m *MockPostgres) GetUserEmail(email string) (*models.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, user := range m.users {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, errors.New("record not found")
}

// GetUserPassword возвращает пароль по ID
func (m *MockPostgres) GetUserPassword(userId string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if password, exists := m.passwords[userId]; exists {
		return password, nil
	}
	return "", errors.New("record not found")
}

// SaveUser сохраняет пользователя
func (m *MockPostgres) SaveUser(user *models.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, v := range m.users {
		if v.Email == user.Email {
			return errors.New("duplicate key value violates unique constraint")
		}
	}

	m.users[user.Id] = user
	return nil
}

// SaveRoom сохраняет переговорку
func (m *MockPostgres) SaveRoom(room *models.Room) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rooms[room.Id] = room
	return nil
}

// ListRooms возвращает список всех переговорок
func (m *MockPostgres) ListRooms() (*[]models.Room, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var rooms []models.Room
	for _, room := range m.rooms {
		rooms = append(rooms, *room)
	}
	return &rooms, nil
}

// GetRoom возвращает переговорку по ID
func (m *MockPostgres) GetRoom(roomId string) (*models.Room, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if room, exists := m.rooms[roomId]; exists {
		return room, nil
	}
	return nil, errors.New("record not found")
}

// GetShedule возвращает расписание по ID
func (m *MockPostgres) GetShedule(sheduleId string) (*models.Schedule, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if schedule, exists := m.schedules[sheduleId]; exists {
		return schedule, nil
	}
	return nil, errors.New("record not found")
}

// GetSheduleRoom возвращает расписание по ID переговорки
func (m *MockPostgres) GetSheduleRoom(roomId string) (*models.Schedule, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, schedule := range m.schedules {
		if schedule.RoomId == roomId {
			return schedule, nil
		}
	}
	return nil, errors.New("record not found")
}

// SaveShedule сохраняет расписание
func (m *MockPostgres) SaveShedule(schedule *models.Schedule) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.schedules[schedule.Id] = schedule
	return nil
}

// SaveSlot сохраняет слот
func (m *MockPostgres) SaveSlot(slot *models.Slot) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.slots[slot.Id] = slot
	return nil
}

// GetSlot возвращает слот по ID
func (m *MockPostgres) GetSlot(slotId string) (*models.Slot, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if slot, exists := m.slots[slotId]; exists {
		return slot, nil
	}
	return nil, errors.New("record not found")
}

// SaveListSlots сохраняет список слотов
func (m *MockPostgres) SaveListSlots(slots *[]models.Slot) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, slot := range *slots {
		m.slots[slot.Id] = &slot
	}
	return nil
}

// ListSlots возвращает слоты по ID переговорки и диапазону времени
func (m *MockPostgres) ListSlots(roomId string, dateTimeStart time.Time, dateTimeEnd time.Time) (*[]models.Slot, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var result []models.Slot
	for _, slot := range m.slots {
		if slot.RoomId == roomId && !slot.Start.Before(dateTimeStart) && !slot.End.After(dateTimeEnd) {
			result = append(result, *slot)
		}
	}
	return &result, nil
}

// ListSlotsNotBooked возвращает свободные слоты по ID переговорки и диапазону времени
func (m *MockPostgres) ListSlotsNotBooked(roomId string, dateTimeStart time.Time, dateTimeEnd time.Time) (*[]models.Slot, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var result []models.Slot
	for _, slot := range m.slots {
		if slot.RoomId == roomId && !slot.Start.Before(dateTimeStart) && !slot.End.After(dateTimeEnd) {
			// Проверка, что слот не забронирован
			isBooked := false
			for _, booking := range m.bookings {
				if booking.SlotId == slot.Id && booking.Status == "active" {
					isBooked = true
					break
				}
			}
			if !isBooked {
				result = append(result, *slot)
			}
		}
	}
	return &result, nil
}

// GetBookingSlot возвращает бронирование по ID слота
func (m *MockPostgres) GetBookingSlot(slotID string) (*models.Booking, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, booking := range m.bookings {
		if booking.SlotId == slotID && booking.Status == "active" {
			return booking, nil
		}
	}
	return nil, errors.New("record not found")
}

// CreateBooking создаёт новое бронирование
func (m *MockPostgres) CreateBooking(booking *models.Booking) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.bookings[booking.Id] = booking
	return nil
}

// GetListBookingsPagination возвращает список бронирований с пагинацией
func (m *MockPostgres) GetListBookingsPagination(page int, size int) (*[]models.Booking, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var result []models.Booking
	start := (page - 1) * size
	count := 0
	for _, booking := range m.bookings {
		if count >= start && len(result) < size {
			result = append(result, *booking)
		}
		count++
		if len(result) >= size {
			break
		}
	}
	return &result, nil
}

// GetListBookingUser возвращает список бронирований пользователя
func (m *MockPostgres) GetListBookingUser(userId string) (*[]models.Booking, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var result []models.Booking
	for _, booking := range m.bookings {
		if booking.UserId == userId {
			result = append(result, *booking)
		}
	}
	return &result, nil
}

// GetBooking возвращает бронирование по ID
func (m *MockPostgres) GetBooking(bookingId string) (*models.Booking, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if booking, exists := m.bookings[bookingId]; exists {
		return booking, nil
	}
	return nil, errors.New("record not found")
}

// UpdateBooking обновляет бронирование
func (m *MockPostgres) UpdateBooking(booking *models.Booking) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.bookings[booking.Id] = booking
	return nil
}
