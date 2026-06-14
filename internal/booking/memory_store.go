package booking

type MemoryStore struct {
	// seats --> booking
	bookings map[string]Booking
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		bookings: make(map[string]Booking),
	}
}

func (m *MemoryStore) Create(b Booking) error {
	// If seat booking already exists
	if _, ok := m.bookings[b.SeatID]; ok {
		return ErrSeatsAlreadyBooked
	}

	m.bookings[b.SeatID] = b
	return nil
}

func (m *MemoryStore) ListBookings(movieID string) []Booking {
	var result []Booking
	for _, b := range m.bookings {
		if b.MovieID == movieID {
			result = append(result, b)
		}
	}
	return result
}
