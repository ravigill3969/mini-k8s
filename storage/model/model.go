package model

import "time"

type ServiceEntry struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	BinaryPath string    `json:"path"`
	CreatedAt  time.Time `json:"created_at"`
}

type Registry struct {
	Services []ServiceEntry `json:"services"`
}
