package repository

import (
	"container/heap"
	"errors"
	"time"

	"github.com/andrianggoro21/parking-app/internal/domain"
	"github.com/andrianggoro21/parking-app/pkg/calculator"
)

type MinHeap []int

func (h MinHeap) Len() int           { return len(h) }
func (h MinHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h MinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *MinHeap) Push(x interface{}) {
	*h = append(*h, x.(int))
}

func (h *MinHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

type ParkingRepository struct {
	capacity       int
	slots          map[int]*domain.Car // slot number -> car
	carToSlot      map[string]int      // car number -> slot number
	availableSlots *MinHeap            // min heap for nearest slot allocation
}

func NewParkingRepository() *ParkingRepository {
	return &ParkingRepository{
		slots:     make(map[int]*domain.Car),
		carToSlot: make(map[string]int),
	}
}

func (r *ParkingRepository) CreateParkingLot(capacity int) error {
	if capacity <= 0 {
		return errors.New("capacity must be greater than 0")
	}

	r.capacity = capacity
	r.slots = make(map[int]*domain.Car)
	r.carToSlot = make(map[string]int)

	h := make(MinHeap, capacity)
	for i := 0; i < capacity; i++ {
		h[i] = i + 1 
	}
	heap.Init(&h)
	r.availableSlots = &h

	return nil
}

func (r *ParkingRepository) Park(carNumber string) (int, error) {
	if r.capacity == 0 {
		return 0, errors.New("parking lot not created")
	}

	if _, exists := r.carToSlot[carNumber]; exists {
		return 0, errors.New("car already parked")
	}

	if r.availableSlots.Len() == 0 {
		return 0, errors.New("parking lot is full")
	}

	slotNumber := heap.Pop(r.availableSlots).(int)

	car := &domain.Car{
		CarNumber:  carNumber,
		SlotNumber: slotNumber,
		ParkedAt:   time.Now(),
	}

	r.slots[slotNumber] = car
	r.carToSlot[carNumber] = slotNumber

	return slotNumber, nil
}

func (r *ParkingRepository) Leave(carNumber string, hours int) (int, int, error) {
	slotNumber, exists := r.carToSlot[carNumber]
	if !exists {
		return 0, 0, errors.New("car not found")
	}

	charge := calculator.CalculateCharge(hours)

	delete(r.slots, slotNumber)
	delete(r.carToSlot, carNumber)

	heap.Push(r.availableSlots, slotNumber)

	return slotNumber, charge, nil
}

func (r *ParkingRepository) Status() []domain.ParkingSlot {
	var slots []domain.ParkingSlot

	for i := 1; i <= r.capacity; i++ {
		car, occupied := r.slots[i]
		slots = append(slots, domain.ParkingSlot{
			SlotNumber: i,
			Car:        car,
			IsOccupied: occupied,
		})
	}

	return slots
}

func (r *ParkingRepository) GetCapacity() int {
	return r.capacity
}
