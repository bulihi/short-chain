package models

import (
	"time"
)

type ShortLink struct {
	ID           int        `json:"id"`
	Title        string     `json:"title"`
	ShortCode    string     `json:"short_code"`
	OriginalURLs []string   `json:"original_urls"`
	FallbackURL  string     `json:"fallback_url"`
	Clicks       int        `json:"clicks"`
	Remark       string     `json:"remark"`
	ExpireTime   *time.Time `json:"expire_time"`
	CreateTime   time.Time  `json:"create_time"`
	Status       int        `json:"status"`
}

type ShortLinkCreate struct {
	Title        string     `json:"title"`
	OriginalURLs []string   `json:"original_urls"`
	FallbackURL  string     `json:"fallback_url"`
	Remark       string     `json:"remark"`
	ExpireTime   *time.Time `json:"expire_time"`
	Status       int        `json:"status"`
}

type ShortLinkUpdate struct {
	Title        string     `json:"title"`
	OriginalURLs []string   `json:"original_urls"`
	FallbackURL  string     `json:"fallback_url"`
	Remark       string     `json:"remark"`
	ExpireTime   *time.Time `json:"expire_time"`
	Status       int        `json:"status"`
}
