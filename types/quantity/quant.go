package quantity

import (
	"encoding/json"
	"fmt"
)

type Unit string

type quant struct {
	Amount int  `json:"amount" yaml:"amount"`
	Unit   Unit `json:"unit" yaml:"unit"`
}

type Quant struct {
	amount int  // Количество
	unit   Unit // Единица измерения
}

func (that *Quant) Unit() Unit {
	return that.unit
}

func (that *Quant) Amount() int {
	return that.amount
}

func (that *Quant) String() string {
	if that == nil {
		return ""
	}
	return fmt.Sprintf("%d*%s", that.amount, that.unit)
}

func (that *Quant) IsZero() bool {
	return that == nil || that.amount == 0
}

func (that *Quant) IsEqual(other *Quant) bool {
	if that == nil && other == nil {
		return true
	}
	if that == nil || other == nil {
		return false
	}
	return that.unit == other.unit && that.amount == other.amount
}

func (that *Quant) IsLess(other *Quant) bool {
	if that == nil && other == nil {
		return false
	}
	if that == nil || other == nil {
		return true
	}
	return that.unit == other.unit && that.amount < other.amount
}

func (that *Quant) IsGreater(other *Quant) bool {
	if that == nil && other == nil {
		return false
	}
	if that == nil || other == nil {
		return true
	}
	return that.unit == other.unit && that.amount > other.amount
}

func (that *Quant) MarshalJSON() ([]byte, error) {
	if that == nil {
		return []byte("null"), nil
	}

	return json.Marshal(quant{Amount: that.amount, Unit: that.unit})
}

func (that *Quant) UnmarshalJSON(data []byte) error {
	if that == nil {
		return fmt.Errorf("UnmarshalJSON on nil pointer")
	}

	var q quant
	if err := json.Unmarshal(data, &q); err != nil {
		return err
	}

	that.amount = q.Amount
	that.unit = q.Unit

	return nil
}

func NewQuant(amount int, unit Unit) *Quant {
	return &Quant{amount: amount, unit: unit}
}
