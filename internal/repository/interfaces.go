package repository

import (
	"github.com/spacebuckett/ride-sharing/internal/domain"
)

// REPO IS FOR DATA STORAGE
// REPO = INFRA
type UserRepo interface {
	GetUser(id string) (domain.User, error)
}

type CaptainRepo interface {
	GetAvailableCaptains() ([]domain.Captain, error)
	MarkCaptainBusy(id string) error
}

type RideRepo interface {
	SaveRide(ride *domain.Ride) error
}

type FareCalculator interface {
	CalculateFare(User domain.User, Captain domain.Captain) float64
}
