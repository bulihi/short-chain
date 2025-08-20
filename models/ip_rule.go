package models

import (
	"time"
)

type IPRule struct {
	ID         int       `json:"id"`
	IP         string    `json:"ip"`
	IPRange    string    `json:"ip_range"`
	Type       string    `json:"type"` // "whitelist" or "blacklist"
	Remark     string    `json:"remark"`
	CreateTime time.Time `json:"create_time"`
	Status     int       `json:"status"`
}

type IPRuleCreate struct {
	IP      string `json:"ip"`
	IPRange string `json:"ip_range"`
	Type    string `json:"type"`
	Remark  string `json:"remark"`
	Status  int    `json:"status"`
}

type IPRuleUpdate struct {
	IP      string `json:"ip"`
	IPRange string `json:"ip_range"`
	Type    string `json:"type"`
	Remark  string `json:"remark"`
	Status  int    `json:"status"`
}
