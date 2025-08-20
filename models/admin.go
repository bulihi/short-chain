package models

import (
	"time"
)

type Admin struct {
	ID         int        `json:"id"`
	Username   string     `json:"username"`
	Password   string     `json:"password"`
	Email      string     `json:"email"`
	CreateTime time.Time  `json:"create_time"`
	LastLogin  *time.Time `json:"last_login"`
	Status     int        `json:"status"`
}

type AdminCreate struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
}

type AdminLogin struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
