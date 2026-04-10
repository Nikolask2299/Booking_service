package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type DaysOfWeek []int32

func (d DaysOfWeek) MarshalJSON() ([]byte, error) {
    return json.Marshal([]int32(d))
}

func (d DaysOfWeek) Value() (driver.Value, error) {
    if len(d) == 0 {
        return nil, nil
    }
    return json.Marshal(d)
}

func (d *DaysOfWeek) Scan(value interface{}) error {
    if value == nil {
        *d = nil
        return nil
    }

    var bytes []byte
    switch v := value.(type) {
    case []byte:
        bytes = v
    case string:
        bytes = []byte(v)
    default:
        return fmt.Errorf("cannot scan %T into DaysOfWeek", value)
    }

    var days []int32
    if err := json.Unmarshal(bytes, &days); err != nil {
        return err
    }

    *d = DaysOfWeek(days)
    return nil
}


type Schedule struct {
	Id string `json:"id,omitempty" gorm:"primaryKey"`
	RoomId string `json:"roomId" gorm:"column:room_id;not null;unique"`
	// 1=Пн .. 7=Вс, дни доступности. Каждое значение должно быть в диапазоне 1–7.
	DaysOfWeek DaysOfWeek `json:"daysOfWeek" gorm:"column:days_of_week;type:jsonb;not null"`
	// Время начала (HH:MM) в рамках дня. Интерпретируется как UTC.
	StartTime string `json:"startTime" gorm:"column:start_time;type:time;not null"`
	// Время окончания (HH:MM) в рамках дня. Интерпретируется как UTC.
	EndTime string `json:"endTime" gorm:"column:end_time;type:time;not null"`
}
