package house

import "fmt"

type Type string

const (
	TypeStandard Type = "standard"
	TypeBig      Type = "big"
)

type House struct {
	ID       int
	Type     Type
	Capacity int
	Open     bool
}

func (h *House) SetOpen(open bool, hasActiveReservations bool) error {
	if !open && h.Open && hasActiveReservations {
		return ErrHasReservations
	}
	h.Open = open
	return nil
}

func ParseType(value string) (Type, error) {
	switch Type(value) {
	case TypeStandard, TypeBig:
		return Type(value), nil
	default:
		return "", fmt.Errorf("unknown house type: %q", value)
	}
}
