package usecase

import (
	"fmt"

	"github.com/andrianggoro21/parking-app/internal/domain"
)

type ParkingUsecase struct {
	repo domain.ParkingLot
}

func NewParkingUsecase(repo domain.ParkingLot) *ParkingUsecase {
	return &ParkingUsecase{
		repo: repo,
	}
}

func (u *ParkingUsecase) CreateParkingLot(capacity int) string {
	err := u.repo.CreateParkingLot(capacity)
	if err != nil {
		return fmt.Sprintf("Error: %s", err.Error())
	}
	return fmt.Sprintf("Created a parking lot with %d slots", capacity)
}

func (u *ParkingUsecase) Park(carNumber string) string {
	slotNumber, err := u.repo.Park(carNumber)
	if err != nil {
		if err.Error() == "parking lot is full" {
			return "Sorry, parking lot is full"
		}
		return fmt.Sprintf("Error: %s", err.Error())
	}
	return fmt.Sprintf("Allocated slot number: %d", slotNumber)
}

func (u *ParkingUsecase) Leave(carNumber string, hours int) string {
	slotNumber, charge, err := u.repo.Leave(carNumber, hours)
	if err != nil {
		if err.Error() == "car not found" {
			return fmt.Sprintf("Registration number %s not found", carNumber)
		}
		return fmt.Sprintf("Error: %s", err.Error())
	}
	return fmt.Sprintf("Registration number %s with Slot Number %d is free with Charge $%d",
		carNumber, slotNumber, charge)
}

func (u *ParkingUsecase) Status() string {
	slots := u.repo.Status()

	// Filter only occupied slots
	var output string
	output += "Slot No. Registration No.\n"

	hasOccupied := false
	for _, slot := range slots {
		if slot.IsOccupied {
			output += fmt.Sprintf("%d %s\n", slot.SlotNumber, slot.Car.CarNumber)
			hasOccupied = true
		}
	}

	if !hasOccupied {
		return "Parking lot is empty"
	}

	return output
}
