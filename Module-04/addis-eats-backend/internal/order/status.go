package order

import (
	"encoding/json"
	"errors"
	"fmt"
)

var ErrIllegalTransition = errors.New("illegal status transition")

type Status int

const (
	StatusPlaced Status = iota
	StatusAccepted
	StatusCooking
	StatusOnTheWay
	StatusDelivered
)

func (s Status) String() string {
	switch s {
	case StatusPlaced:
		return "placed"
	case StatusAccepted:
		return "accepted"
	case StatusCooking:
		return "cooking"
	case StatusOnTheWay:
		return "on_the_way"
	case StatusDelivered:
		return "delivered"
	default:
		return "unknown"
	}
}

func ParseStatus(str string) (Status, error) {
	switch str {
	case "placed":
		return StatusPlaced, nil
	case "accepted":
		return StatusAccepted, nil
	case "cooking":
		return StatusCooking, nil
	case "on_the_way":
		return StatusOnTheWay, nil
	case "delivered":
		return StatusDelivered, nil
	default:
		return Status(-1), fmt.Errorf("invalid status string: %s", str)
	}
}

func (s Status) CanTransitionTo(next Status) bool {
	return next == s+1
}

func (s Status) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

func (s *Status) UnmarshalJSON(b []byte) error {
	var str string
	if err := json.Unmarshal(b, &str); err != nil {
		return err
	}
	st, err := ParseStatus(str)
	if err != nil {
		return err
	}
	*s = st
	return nil
}
