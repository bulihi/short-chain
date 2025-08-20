package models

type IPRegKey struct {
	ID      int    `json:"id"`
	Key     string `json:"key"`
	Status  string `json:"status"`
	Credits string `json:"credits"`
}

type IPRegKeyCreate struct {
	Key string `json:"key"`
}

type IPRegKeyUpdate struct {
	Key string `json:"key"`
}

type IPRegKeyMetaUpdate struct {
	Status  string `json:"status"`
	Credits string `json:"credits"`
}
