package domain

type RideStatus string

const (
	RideStatusRequested RideStatus = "requested"
	RideStatusAssigned  RideStatus = "assigned"
	RideStatusCompleted RideStatus = "completed"
)

type Ride struct {
	ID        string
	UserID    string
	CaptainID string
	Fare      float64
	Status    RideStatus
}
