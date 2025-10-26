package models

import (
    "golang.org/x/crypto/bcrypt"
    "gorm.io/gorm"
)

type User struct {
    gorm.Model
    Name        string  `json:"name" gorm:"not null"`
    Email       string  `json:"email" gorm:"unique;not null"`
    Password    string  `json:"-" gorm:"not null"` // Never send password in JSON response
    Phone       string  `json:"phone" gorm:"unique"`
    Role        string  `json:"role" gorm:"type:varchar(20);default:'rider'"` // rider or driver
    IsAvailable bool    `json:"is_available" gorm:"default:false"` // For drivers
    Rating      float64 `json:"rating" gorm:"default:0"`
    TotalRides  int     `json:"total_rides" gorm:"default:0"`
}

// HashPassword hashes the user's password using bcrypt
func (u *User) HashPassword(password string) error {
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        return err
    }
    u.Password = string(hashedPassword)
    return nil
}

// CheckPassword compares the provided password with the hashed password
func (u *User) CheckPassword(password string) error {
    return bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
}
