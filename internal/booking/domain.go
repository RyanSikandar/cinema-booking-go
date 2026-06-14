package booking

import "errors"

var (
	ErrSeatsAlreadyBooked = errors.New("seats already booked")
)

type (
	Booking struct {
		ID      string
		MovieID string
		SeatID  string
		UserID  string
		Status  string
	}

	Store interface {
		Create(b Booking) error
		ListBookings(movieID string) []Booking
	}
)
