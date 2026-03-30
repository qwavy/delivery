package order

import (
	"delivery/internal/core/domain/model/kernel"
	"fmt"

	"github.com/google/uuid"
)

var (
	ErrOrderAlreadyClosed = fmt.Errorf("order already closed")
	ErrOrderNotAssigned   = fmt.Errorf("order not assigned")
)

type Order struct {
	id        uuid.UUID
	courierID uuid.UUID
	location  kernel.Location
	volume    int
	status    Status
}

func NewOrder(id uuid.UUID, location kernel.Location, volume int) (*Order, error) {
	return &Order{
			id:        id,
			courierID: uuid.Nil,
			location:  location,
			volume:    volume,
			status:    StatusCreated},
		nil
}

func (o *Order) Id() uuid.UUID {
	return o.id
}

func (o *Order) CourierID() uuid.UUID {
	return o.courierID
}

func (o *Order) Location() kernel.Location {
	return o.location
}

func (o *Order) Volume() int {
	return o.volume
}

func (o *Order) Status() Status {
	return o.status
}

func (o *Order) Equals(anotherOrder *Order) bool {
	return o.id == anotherOrder.id
}

func (o *Order) Assign(courierID uuid.UUID) error {
	o.courierID = courierID
	o.status = StatusAssigned

	return nil
}

func (o *Order) Complete() error {
	if o.status == StatusCompleted {
		return ErrOrderAlreadyClosed
	}

	if o.status != StatusAssigned {
		return ErrOrderNotAssigned
	}

	o.status = StatusCompleted

	return nil
}
