package main

import (
	_ "embed"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

var jwtSecret string

var db *gorm.DB

var (
	fileLocks = struct {
		sync.RWMutex
		m map[uint]*sync.RWMutex
	}{m: make(map[uint]*sync.RWMutex)}
	uploadMutex    sync.Mutex
	thumbnailMutex sync.Map
)

type Config struct {
	ID    uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Key   string `gorm:"uniqueIndex;type:varchar(100);not null" json:"key"`
	Value string `gorm:"not null" json:"value"`
}

type User struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Username  string    `gorm:"uniqueIndex;type:varchar(100);not null" json:"username"`
	Password  string    `gorm:"not null" json:"-"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

type Claims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

type Post struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Title     string    `gorm:"type:varchar(255);not null" json:"title"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	UserID    uint      `gorm:"not null;index" json:"userId"`
	Revision  uint      `gorm:"not null;default:1" json:"revision"`
	Delf      bool      `gorm:"not null;default:false" json:"delf"`
	Attaches  []Attach  `gorm:"foreignKey:PostID;constraint:OnDelete:CASCADE" json:"attaches"`
	Comments  []Comment `gorm:"foreignKey:PostID;constraint:OnDelete:CASCADE" json:"comments"`
}

type Attach struct {
	ID     uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	PostID uint   `gorm:"not null;index" json:"postId"`
	Fid    uint   `gorm:"not null" json:"fid"`
	Type   string `gorm:"type:varchar(50);not null" json:"type"`
}

type Comment struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	PostID    uint      `gorm:"not null;index" json:"postId"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UserID    uint      `gorm:"not null;index" json:"userId"`
	Content   string    `gorm:"type:text;not null" json:"content"`
}
