package quantity

import (
	"encoding/json"
	"fmt"
)

type Unit string

type quant struct {
	Quantity int64 `json:"quantity" yaml:"quantity"`
	Unit     Unit  `json:"unit" yaml:"unit"`
}

type Quant struct {
	quantity int64 // Количество
	unit     Unit  // Единица измерения
}

func (that *Quant) Clone() *Quant {
	if that == nil {
		return nil
	}

	return &Quant{quantity: that.quantity, unit: that.unit}
}

func (that *Quant) Unit() Unit {
	return that.unit
}

func (that *Quant) Quantity() int64 {
	return that.quantity
}

func (that *Quant) String() string {
	if that == nil {
		return ""
	}
	return fmt.Sprintf("%d*%s", that.quantity, that.unit)
}

func (that *Quant) IsZero() bool {
	return that == nil || that.quantity == 0
}

func (that *Quant) IsEqual(other *Quant) bool {
	if that == nil && other == nil {
		return true
	}
	if that == nil || other == nil {
		return false
	}
	return that.unit == other.unit && that.quantity == other.quantity
}

func (that *Quant) IsLess(other *Quant) bool {
	if that == nil && other == nil {
		return false
	}
	if that == nil || other == nil {
		return true
	}
	return that.unit == other.unit && that.quantity < other.quantity
}

func (that *Quant) IsGreater(other *Quant) bool {
	if that == nil && other == nil {
		return false
	}
	if that == nil || other == nil {
		return true
	}
	return that.unit == other.unit && that.quantity > other.quantity
}

func (that *Quant) MarshalJSON() ([]byte, error) {
	if that == nil {
		return []byte("null"), nil
	}

	return json.Marshal(quant{Quantity: that.quantity, Unit: that.unit})
}

func (that *Quant) UnmarshalJSON(data []byte) error {
	if that == nil {
		return fmt.Errorf("UnmarshalJSON on nil pointer")
	}

	var q quant
	if err := json.Unmarshal(data, &q); err != nil {
		return err
	}

	that.quantity = q.Quantity
	that.unit = q.Unit

	return nil
}

func NewQuant(quantity int64, unit Unit) *Quant {
	return &Quant{quantity: quantity, unit: unit}
}
