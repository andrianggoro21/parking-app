package domain

import "time"

type Car struct {
	CarNumber string
	SlotNumber int
	ParkedAt time.Time
}

type ParkingSlot struct {
	SlotNumber int
	Car        *Car
	IsOccupied bool
}

type ParkingLot interface {
	CreateParkingLot(capacity int) error
	Park(carNumber string) (int, error)
	Leave(carNumber string, hours int) (int, int, error)
	Status() []ParkingSlot
	GetCapacity() int
}
