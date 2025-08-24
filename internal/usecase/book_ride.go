package usecase

import (
	"fmt"
	"github.com/spacebuckett/ride-sharing/internal/domain"
	"github.com/spacebuckett/ride-sharing/internal/repository"
)

type RideService struct {
	userRepo    repository.UserRepo
	captainRepo repository.CaptainRepo
	rideRepo    repository.RideRepo
	fareCalc    repository.FareCalculator
}

func (s *RideService) BookRide(userId string) (*domain.Ride, error) {
	user, err := s.userRepo.GetUser(userId)

	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	captains, err := s.captainRepo.GetAvailableCaptains()
	if err != nil {
		return nil, fmt.Errorf("no captains found: %w", err)
	}

	captain := captains[0]
	fare := s.fareCalc.CalculateFare(user, captain)

	ride := &domain.Ride{
		ID:        "someUuid",
		UserID:    user.ID,
		CaptainID: captain.ID,
		Fare:      fare,
		Status:    domain.RideStatusAssigned,
	}

	if err := s.rideRepo.SaveRide(ride); err != nil {
		return nil, err
	}

	if err := s.captainRepo.MarkCaptainBusy(captain.ID); err != nil {
		return nil, err
	}

	return ride, nil
}
