package main

import (
	"time"

	"github.com/google/uuid"
	"github.com/thekolaj/chirpy/internal/database"
)

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func databaseChirpToChirp(ch database.Chirp) Chirp {
	return Chirp{
		ID:        ch.ID,
		CreatedAt: ch.CreatedAt,
		UpdatedAt: ch.UpdatedAt,
		Body:      ch.Body,
		UserID:    ch.UserID,
	}
}

func databaseChirpsToChirps(chirps []database.Chirp) []Chirp {
	result := make([]Chirp, 0, len(chirps))
	for _, ch := range chirps {
		result = append(result, databaseChirpToChirp(ch))
	}
	return result
}
