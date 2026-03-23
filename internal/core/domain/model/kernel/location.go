package kernel

import (
	"delivery/internal/pkg/errs"
	"fmt"
	"math"
	"math/rand/v2"
)

const (
	minX = 1
	minY = 1
	maxX = 10
	maxY = 10
)

type Location struct {
	x     int
	y     int
	isSet bool
}

func NewLocation(x, y int) (Location, error) {
	if x < minX || x > maxX {
		return Location{}, errs.NewMustBeBetween("x", x, minX, maxX)
	}

	if y < minY || y > maxY {
		return Location{}, errs.NewMustBeBetween("y", y, minY, maxY)
	}

	return Location{
		x:     x,
		y:     y,
		isSet: true,
	}, nil
}

func (l Location) X() int {
	return l.x
}

func (l Location) Y() int {
	return l.y
}

func (l Location) Equals(other Location) bool {
	return other == l
}

func (l Location) IsEmpty() bool {
	return !l.isSet
}

func (l Location) DistanceTo(target Location) (int, error) {
	if l.IsEmpty() {
		return 0, errs.NewValueIsRequired("location")
	}

	return int(
		math.Abs(float64(l.x-target.x)) + math.Abs(float64(l.y-target.y)),
	), nil
}

func (l Location) NewRandomLocation() Location {
	randomX := minX + rand.IntN(maxX)
	randomY := minY + rand.IntN(maxY)

	location, err := NewLocation(randomX, randomY)
	if err != nil {
		panic(fmt.Sprintf(
			"unable to create random location with x: %d, y: %d, err: %v", x, y, err,
		))
	}

	return location
}
