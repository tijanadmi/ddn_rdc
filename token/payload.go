package token

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidToken = errors.New("token is invalid")
	ErrExpiredToken = errors.New("token has expired")
)

type Type string

const (
	Access  Type = "access"
	Refresh Type = "refresh"
)

type Payload struct {
	ID        uuid.UUID `json:"id"`
	IDUser    int64     `json:"user_id"`
	Username  string    `json:"username"`
	Role      []string  `json:"role"`
	TokenType Type      `json:"token_type"`
	IssuedAt  time.Time `json:"issued_at"`
	ExpiredAt time.Time `json:"expired_at"`
}

func NewPayload(idUser int64, username string, roles []string, kind Type, duration time.Duration) (*Payload, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	payload := &Payload{
		ID: id, IDUser: idUser, Username: username,
		Role: append([]string{}, roles...), TokenType: kind,
		IssuedAt: now, ExpiredAt: now.Add(duration),
	}
	if err := payload.Valid(); err != nil {
		return nil, err
	}
	return payload, nil
}

func (p *Payload) Valid() error {
	now := time.Now()
	if p.ID == uuid.Nil || p.IDUser <= 0 || strings.TrimSpace(p.Username) == "" ||
		p.Role == nil || (p.TokenType != Access && p.TokenType != Refresh) ||
		p.IssuedAt.IsZero() || !p.ExpiredAt.After(p.IssuedAt) || p.IssuedAt.After(now) {
		return ErrInvalidToken
	}
	if !now.Before(p.ExpiredAt) {
		return ErrExpiredToken
	}
	return nil
}
