package booking

import "sync"

type ConcurrentStore struct {
	// seats --> booking
	bookings map[string]Booking
	sync.RWMutex
}

func NewConcurrentStore() *ConcurrentStore {
	return &ConcurrentStore{
		bookings: make(map[string]Booking),
	}
}

func (s *ConcurrentStore) Create(b Booking) error {
	// If seat booking already exists
	s.Lock()
	defer s.Unlock()

	if _, ok := s.bookings[b.SeatID]; ok {
		return ErrSeatsAlreadyBooked
	}

	s.bookings[b.SeatID] = b
	return nil
}

func (s *ConcurrentStore) ListBookings(movieID string) []Booking {
	s.RLock()
	defer s.RUnlock()

	var result []Booking
	for _, b := range s.bookings {
		if b.MovieID == movieID {
			result = append(result, b)
		}
	}
	return result
}
