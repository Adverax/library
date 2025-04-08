package quantity

import (
	"encoding/json"
	"fmt"
)

type QuantString string // QuantString - строка, представляющая количество в виде "число*единица,число*единица,..."

type Quantity struct {
	scheme *Scheme
	items  []*Quant
}

func (that *Quantity) Scheme() *Scheme {
	return that.scheme
}

func (that *Quantity) SetScheme(scheme *Scheme) {
	that.scheme = scheme
}

func (that *Quantity) String() string {
	if that == nil || that.items == nil {
		return ""
	}

	var str string
	for _, item := range that.items {
		if item.amount == 0 {
			continue
		}
		str += item.String() + ","
	}

	return str[:len(str)-1]
}

func (that *Quantity) indexOf(unit Unit) int {
	for i, item := range that.items {
		if item.unit == unit {
			return i
		}
	}

	return -1
}

func (that *Quantity) lookup(unit Unit) *Quant {
	index := that.indexOf(unit)
	if index == -1 {
		return nil
	}

	return that.items[index]
}

func (that *Quantity) Let(quant ...*Quant) error {
	for _, item := range quant {
		q := that.lookup(item.unit)
		if q == nil {
			return fmt.Errorf("unit %s not found in quantity", item.unit)
		}

		q.amount = item.amount
	}
	return nil
}

func (that *Quantity) Sum(other *Quantity) error {
	if other == nil {
		return nil
	}

	if other.scheme != that.scheme {
		return fmt.Errorf("scheme mismatch: %s != %s", that.scheme, other.scheme)
	}

	for _, item := range other.items {
		err := that.Add(item)
		if err != nil {
			return err
		}
	}

	return nil
}

func (that *Quantity) Add(q *Quant) error {
	if q.amount < 0 {
		return that.Sub(&Quant{amount: -q.amount, unit: q.unit})
	}

	index := that.indexOf(q.unit)
	if index == -1 {
		return fmt.Errorf("unit %s not found in quantity", q.unit)
	}

	return that.add(index, q.amount, q.unit)
}

func (that *Quantity) add(index int, amount int, unit Unit) error {
	for index >= 0 {
		found := that.items[index]
		if index == 0 {
			found.amount += amount
			return nil
		}

		sum := found.amount + amount
		s := that.scheme.items[index]
		found.amount = sum % s.amount
		amount = sum / s.amount
		if sum == 0 {
			return nil
		}
		index--
	}

	return fmt.Errorf("unit %s not found in scheme", unit)
}

func (that *Quantity) Sub(q *Quant) error {
	if q.amount < 0 {
		return that.Add(&Quant{amount: -q.amount, unit: q.unit})
	}

	index := that.indexOf(q.unit)
	if index == -1 {
		return fmt.Errorf("unit %s not found in quantity", q.unit)
	}

	return that.sub(index, q.amount)
}

func (that *Quantity) sub(index int, amount int) error {
	if index < 0 {
		return nil
	}

	found := that.items[index]
	if index == 0 {
		if found.amount < amount {
			return fmt.Errorf("not enough quantity to subtract")
		}
		found.amount -= amount
		return nil
	}

	sub := found.amount - amount
	s := that.scheme.items[index]
	if sub >= 0 {
		found.amount = sub
		return nil
	}

	sub = -sub
	amount = sub / s.amount

	err := that.sub(index-1, amount+1)
	if err != nil {
		return err
	}

	found.amount = s.amount - sub
	return nil
}

func (that *Quantity) Encode() (*Quant, error) {
	return that.scheme.Encode(that, that.scheme.Atoms())
}

func (that *Quantity) MarshalJSON() ([]byte, error) {
	if that == nil {
		return []byte("null"), nil
	}

	return json.Marshal(that.pack())
}

func (that *Quantity) UnmarshalJSON(data []byte) error {
	if that == nil {
		return fmt.Errorf("UnmarshalJSON on nil pointer")
	}

	var q []*Quant
	if err := json.Unmarshal(data, &q); err != nil {
		return err
	}
	qq, err := that.scheme.normalize(q)
	if err != nil {
		return err
	}
	that.items = qq
	return nil
}

func (that *Quantity) pack() []*Quant {
	quant := make([]*Quant, 0, len(that.items))
	for _, item := range that.items {
		if item.amount != 0 {
			quant = append(quant, item)
		}
	}
	return quant
}

func (that *Quantity) Atoms() Unit {
	for i := len(that.items) - 1; i >= 0; i-- {
		if that.items[i].amount != 0 {
			return that.items[i].unit
		}
	}

	return ""
}

func (that *Quantity) Items() []*Quant {
	return that.items
}

func (that *Quantity) IsZero() bool {
	if that == nil || that.items == nil {
		return true
	}

	for _, item := range that.items {
		if item.amount != 0 {
			return false
		}
	}

	return true
}

func (that *Quantity) IsEqual(other *Quantity) bool {
	if that == nil && other == nil {
		return true
	}
	if that == nil || other == nil {
		return false
	}
	if that.scheme != other.scheme {
		return false
	}

	for i, item := range that.items {
		if !item.IsEqual(other.items[i]) {
			return false
		}
	}

	return true
}

func (that *Quantity) IsLess(other *Quantity) bool {
	if that == nil && other == nil {
		return false
	}
	if that == nil || other == nil {
		return true
	}
	if that.scheme != other.scheme {
		return false
	}

	for i, item := range that.items {
		if item.IsLess(other.items[i]) {
			return true
		}
	}

	return false
}

func (that *Quantity) IsGreater(other *Quantity) bool {
	if that == nil && other == nil {
		return false
	}
	if that == nil || other == nil {
		return true
	}
	if that.scheme != other.scheme {
		return false
	}

	for i, item := range that.items {
		if item.IsGreater(other.items[i]) {
			return true
		}
	}

	return false
}

func (that *Quantity) Reset() {
	if that == nil {
		return
	}

	for _, item := range that.items {
		item.amount = 0
	}
}

func NewQuantity(scheme *Scheme) *Quantity {
	if scheme == nil {
		return nil
	}

	items := make([]*Quant, len(scheme.items))
	for i, item := range scheme.items {
		items[i] = &Quant{unit: item.unit, amount: 0}
	}

	return &Quantity{
		scheme: scheme,
		items:  items,
	}
}
