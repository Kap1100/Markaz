package database

import "time"

type Student struct {
	ID        uint   `gorm:"primaryKey"`
	FullName  string `gorm:"size:150;not null"`
	Phone     string `gorm:"size:20"`
	CreatedAt time.Time
}

type Teacher struct {
	ID        uint   `gorm:"primaryKey"`
	FullName  string `gorm:"size:150;not null"`
	Phone     string `gorm:"size:20"`
	CreatedAt time.Time
}

type Course struct {
	ID          uint   `gorm:"primaryKey"`
	Name        string `gorm:"size:150; not null"`
	Description string `gorm:"size:255"`
	CreatedAt   time.Time
}

type Group struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"size:150;not null"`
	CreatedAt time.Time
}

type Payment struct {
	ID        uint
	StudentID uint
	Amount    float64 `gorm:"not null"`
	PaidAt    time.Time
}
