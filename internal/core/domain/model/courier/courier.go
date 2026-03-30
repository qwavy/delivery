package courier

import (
	"delivery/internal/core/domain/model/kernel"
	"delivery/internal/core/domain/model/order"
	"fmt"
	"math"

	"github.com/google/uuid"
)

var ErrCourierCantTakeOrder = fmt.Errorf("courier cant take order")

type Courier struct {
	id            uuid.UUID
	name          string
	speed         int
	location      kernel.Location
	storagePlaces []*StoragePlace
}

func NewCourier(name string, speed int, location kernel.Location) (*Courier, error) {
	storagePlace, err := NewStoragePlace("Bag", 10)

	if err != nil {
		return nil, err
	}

	return &Courier{
		id:            uuid.New(),
		name:          name,
		speed:         speed,
		location:      location,
		storagePlaces: []*StoragePlace{storagePlace},
	}, nil
}

func (c *Courier) AddStoragePlace(storagePlace *StoragePlace) error {
	c.storagePlaces = append(c.storagePlaces, storagePlace)

	return nil
}

func (c *Courier) CanTakeOrder(order *order.Order) (bool, error) {
	for _, storagePlace := range c.storagePlaces {
		can, err := storagePlace.CanStore(order.Volume())

		if err != nil {
			return false, err
		}

		if can {
			return can, nil
		}
	}

	return false, nil
}

func (c *Courier) TakeOrder(order *order.Order) error {
	can, err := c.CanTakeOrder(order)
	if err != nil {
		return err
	}

	if !can {
		return ErrCourierCantTakeOrder
	}

	for _, storagePlace := range c.storagePlaces {
		canStore, err := storagePlace.CanStore(order.Volume())

		if err != nil {
			return err
		}

		if !canStore {
			continue
		}

		err = storagePlace.Store(order.Id(), order.Volume())

		if err != nil {
			return err
		}
	}

	return nil
}

func (c *Courier) CloseOrder(order *order.Order) error {
	for _, place := range c.storagePlaces {
		if *place.OrderID() == order.Id() {
			err := place.Clear(order.Id())

			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (c *Courier) CalculateTimeToLocation(order *order.Order) (float64, error) {
	distance, err := c.location.DistanceTo(order.Location())

	if err != nil {
		return 0, err
	}

	return float64(distance) / float64(c.speed), nil
}

func (c *Courier) Move(target kernel.Location) error {
	dx := float64(target.X() - c.location.X())
	dy := float64(target.Y() - c.location.Y())
	remainingRange := float64(c.speed)

	if math.Abs(dx) > remainingRange {
		dx = math.Copysign(remainingRange, dx)
	}
	remainingRange -= math.Abs(dx)

	if math.Abs(dy) > remainingRange {
		dy = math.Copysign(remainingRange, dy)
	}

	newX := c.location.X() + int(dx)
	newY := c.location.Y() + int(dy)

	newLocation, err := kernel.NewLocation(newX, newY)
	if err != nil {
		return err
	}
	c.location = newLocation
	return nil
}
