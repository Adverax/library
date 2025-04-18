package quantity

import (
	"encoding/json"
	"fmt"
	"github.com/shopspring/decimal"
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
		if item.quantity == 0 {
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

		q.quantity = item.quantity
	}
	return nil
}

func (that *Quantity) Sum(other *Quantity) error {
	if other == nil {
		return nil
	}

	if !other.scheme.IsEqual(that.scheme) {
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
	if q.quantity < 0 {
		return that.Sub(&Quant{quantity: -q.quantity, unit: q.unit})
	}

	index := that.indexOf(q.unit)
	if index == -1 {
		return fmt.Errorf("unit %s not found in quantity", q.unit)
	}

	return that.add(index, q.quantity, q.unit)
}

func (that *Quantity) add(index int, quantity int, unit Unit) error {
	for index >= 0 {
		found := that.items[index]
		if index == 0 {
			found.quantity += quantity
			return nil
		}

		sum := found.quantity + quantity
		s := that.scheme.items[index]
		found.quantity = sum % s.quantity
		quantity = sum / s.quantity
		if sum == 0 {
			return nil
		}
		index--
	}

	return fmt.Errorf("unit %s not found in scheme", unit)
}

func (that *Quantity) Sub(q *Quant) error {
	if q.quantity < 0 {
		return that.Add(&Quant{quantity: -q.quantity, unit: q.unit})
	}

	index := that.indexOf(q.unit)
	if index == -1 {
		return fmt.Errorf("unit %s not found in quantity", q.unit)
	}

	return that.sub(index, q.quantity)
}

func (that *Quantity) sub(index int, quantity int) error {
	if index < 0 {
		return nil
	}

	found := that.items[index]
	if index == 0 {
		if found.quantity < quantity {
			return fmt.Errorf("not enough quantity to subtract")
		}
		found.quantity -= quantity
		return nil
	}

	sub := found.quantity - quantity
	s := that.scheme.items[index]
	if sub >= 0 {
		found.quantity = sub
		return nil
	}

	sub = -sub
	quantity = sub / s.quantity

	err := that.sub(index-1, quantity+1)
	if err != nil {
		return err
	}

	found.quantity = s.quantity - sub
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
		if item.quantity != 0 {
			quant = append(quant, item)
		}
	}
	return quant
}

func (that *Quantity) Atoms() Unit {
	for i := len(that.items) - 1; i >= 0; i-- {
		if that.items[i].quantity != 0 {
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
		if item.quantity != 0 {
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
	if !that.scheme.IsEqual(other.scheme) {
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
	if !that.scheme.IsEqual(other.scheme) {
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
	if !that.scheme.IsEqual(other.scheme) {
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
		item.quantity = 0
	}
}

func (that *Quantity) Clone() *Quantity {
	if that == nil {
		return nil
	}

	res := &Quantity{
		scheme: that.scheme,
		items:  make([]*Quant, len(that.items)),
	}

	for i, item := range that.items {
		res.items[i] = item.Clone()
	}

	return res
}

func (that *Quantity) Decimal() (res decimal.Decimal, err error) {
	if that == nil || that.items == nil {
		return
	}

	unit := that.scheme.Primary()
	for _, item := range that.items {
		if item.quantity == 0 {
			continue
		}
		ratio, err := that.scheme.Convert(item.unit, unit)
		if err != nil {
			return res, nil
		}
		res = res.Add(ratio.Mul(decimal.NewFromInt(int64(item.quantity))))
	}

	return
}

func (that *Quantity) Normalize() {
	if that.scheme == nil {
		return
	}

	for i := len(that.items) - 1; i >= 0; i-- {
		item := that.items[i]
		if item.quantity == 0 {
			continue
		}
		if i == 0 {
			break
		}
		s := that.scheme.items[i]
		if item.quantity >= s.quantity {
			_ = that.add(i-1, item.quantity/s.quantity, item.unit)
			item.quantity = item.quantity % s.quantity
		}
	}
}
