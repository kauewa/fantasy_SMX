package entities

type Pilot struct {
	ID           int64
	FullName     string
	RacingNumber *int
	Team         *string
	Manufacturer *string
	PhotoUrl     *string
}
