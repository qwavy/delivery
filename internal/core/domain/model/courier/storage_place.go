package courier

import (
	"delivery/internal/pkg/errs"
	"fmt"

	"github.com/google/uuid"
)

var (
	ErrStoragePlaceIsOccupied      = fmt.Errorf("storage place already occupied")
	ErrOrderVolumeExceedsTotal     = fmt.Errorf("order volume exceeds storage place total volume")
	ErrCannotStoreInStoragePlace   = fmt.Errorf("cannot store order in storage place")
	ErrOrderNotFoundInStoragePlace = fmt.Errorf("cannot find order in storage place")
)

type StoragePlace struct {
	id          uuid.UUID
	name        string
	totalVolume int
	orderID     *uuid.UUID
}

func NewStoragePlace(name string, totalVolume int) (*StoragePlace, error) {
	if name == "" {
		return nil, errs.NewValueIsRequired("name")
	}

	if totalVolume <= 0 {
		return nil, errs.NewValueMustBeGreaterOrEqual("totalValue", totalVolume, 1)
	}

	storagePlace := &StoragePlace{
		id:          uuid.New(),
		name:        name,
		totalVolume: totalVolume,
		orderID:     nil,
	}

	return storagePlace, nil
}

func (s *StoragePlace) Equals(other *StoragePlace) bool {
	return s.id == other.id
}

func (s *StoragePlace) ID() uuid.UUID {
	return s.id
}

func (s *StoragePlace) Name() string {
	return s.name
}

func (s *StoragePlace) TotalVolume() int {
	return s.totalVolume
}

func (s *StoragePlace) OrderID() *uuid.UUID {
	return s.orderID
}

func (s *StoragePlace) CanStore(volume int) (bool, error) {
	if s.IsOccupied() {
		return false, ErrStoragePlaceIsOccupied
	}
	if s.totalVolume < volume {
		return false, ErrOrderVolumeExceedsTotal
	}

	return true, nil
}

func (s *StoragePlace) Store(orderID uuid.UUID, volume int) error {
	canStore, err := s.CanStore(volume)
	if err != nil {
		return err
	}

	if !canStore {
		return ErrCannotStoreInStoragePlace
	}

	s.orderID = &orderID

	return nil
}

func (s *StoragePlace) Clear(orderID uuid.UUID) error {
	if orderID == uuid.Nil {
		return errs.NewValueIsRequired("orderID")
	}
	if s.orderID == nil || *s.orderID != orderID {
		return ErrOrderNotFoundInStoragePlace
	}
	s.orderID = nil
	return nil
}

func (s *StoragePlace) IsOccupied() bool {
	return s.orderID != nil
}
