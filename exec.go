package main

import (
	"encoding/base64"
	"fmt"
	mrand "math/rand"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func initJWTSecret() error {
	var config Config
	err := db.First(&config, "`key` = ?", "jwt_secret").Error
	if err != nil {
		if err != gorm.ErrRecordNotFound {
			return fmt.Errorf("failed to load jwt secret: %w", err)
		}
		b := make([]byte, 32)
		for i := range b {
			b[i] = byte(mrand.Intn(256))
		}
		jwtSecret = base64.StdEncoding.EncodeToString(b)
		config = Config{
			Key:   "jwt_secret",
			Value: jwtSecret,
		}
		if err := db.Create(&config).Error; err != nil {
			return fmt.Errorf("failed to save jwt secret: %w", err)
		}
		fmt.Println("Generated new JWT secret")
	} else {
		jwtSecret = config.Value
		fmt.Println("Loaded JWT secret from database")
	}
	return nil
}

func generateToken(userID uint, username string) (string, error) {
	claims := &Claims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(876000 * time.Hour)), // ~100 years
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtSecret))
}

func get_post(postID uint) Post {
	var post Post
	db.First(&post, postID)
	return post
}

func search(keyword string) []Post {
	var posts []Post
	db.Where("title LIKE ? OR content LIKE ?", "%"+keyword+"%", "%"+keyword+"%").Find(&posts)
	return posts
}
