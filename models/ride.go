package models

import (
    "time"
    "gorm.io/gorm"
)

type Ride struct {
    gorm.Model
    RiderID         uint       `json:"rider_id" gorm:"not null"`
    Rider           User       `json:"rider" gorm:"foreignKey:RiderID"`
    DriverID        *uint      `json:"driver_id"`
    Driver          *User      `json:"driver,omitempty" gorm:"foreignKey:DriverID"`
    PickupLocation  string     `json:"pickup_location" gorm:"not null"`
    PickupLat       float64    `json:"pickup_lat"`
    PickupLng       float64    `json:"pickup_lng"`
    DropoffLocation string     `json:"dropoff_location" gorm:"not null"`
    DropoffLat      float64    `json:"dropoff_lat"`
    DropoffLng      float64    `json:"dropoff_lng"`
    Distance        float64    `json:"distance"` // in kilometers
    Duration        int        `json:"duration"` // in minutes
    Fare            float64    `json:"fare" gorm:"not null"`
    Status          string     `json:"status" gorm:"type:varchar(20);default:'requested'"` // requested, accepted, started, completed, cancelled
    PaymentStatus   string     `json:"payment_status" gorm:"type:varchar(20);default:'pending'"` // pending, paid, failed
    RiderRating     *int       `json:"rider_rating"` // 1-5 stars
    DriverRating    *int       `json:"driver_rating"` // 1-5 stars
    CancelReason    string     `json:"cancel_reason,omitempty"`
    RequestedAt     time.Time  `json:"requested_at" gorm:"autoCreateTime"`
    AcceptedAt      *time.Time `json:"accepted_at,omitempty"`
    StartedAt       *time.Time `json:"started_at,omitempty"`
    CompletedAt     *time.Time `json:"completed_at,omitempty"`
    CancelledAt     *time.Time `json:"cancelled_at,omitempty"`
}
