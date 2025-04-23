package quantity

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/shopspring/decimal"
	"strings"
)

type SchemeString string // SchemeString - строка, представляющая схему в виде "[primary unit::]единица,количество*единица,..."

type Scheme struct {
	items   []*Quant
	primary Unit
}

// Assign copies the values from another scheme to this one.
func (that *Scheme) Assign(other *Scheme) {
	that.primary = other.primary
	that.items = make([]*Quant, len(other.items))

	for i, item := range other.items {
		that.items[i] = &Quant{unit: item.unit, quantity: item.quantity}
	}
}

// String returns the string representation of the scheme
func (that *Scheme) String() string {
	if that.items == nil {
		return ""
	}

	str := string(that.Primary()) + "::"
	for _, item := range that.items {
		str += item.String() + ","
	}

	return str[:len(str)-1]
}

func (that *Scheme) indexOf(unit Unit) int {
	for i, item := range that.items {
		if item.unit == unit {
			return i
		}
	}

	return -1
}

func (that *Scheme) lookup(unit Unit) *Quant {
	index := that.indexOf(unit)
	if index == -1 {
		return nil
	}

	return that.items[index]
}

// Decode returns a Quantity object from a Quant object.
func (that *Scheme) Decode(quant *Quant) (*Quantity, error) {
	index := that.indexOf(quant.unit)
	if index == -1 {
		return nil, errors.New("unit not found in scheme")
	}

	value := quant.quantity
	if value == 0 {
		return nil, nil
	}

	var result []*Quant
	for i := index; i >= 0; i-- {
		q := that.items[i]

		var quantity int64
		if i == 0 {
			quantity = value
		} else {
			quantity = value % q.quantity
		}

		value = value / q.quantity
		qq := &Quant{unit: q.unit, quantity: quantity}
		result = append([]*Quant{qq}, result...)
	}

	return &Quantity{scheme: that, items: result}, nil
}

// Encode кодирует количество в указанную единицу измерения.
// unit - единица измерения, в которую нужно закодировать количество.
// Возвращает количество указанных единиц измерения.
// Терпит неудачу, если количество в меньших единицах измерения не равно нулю (дробное преобразование невозможно).
func (that *Scheme) Encode(quant *Quantity, unit Unit) (*Quant, error) {
	if !that.IsEqual(quant.scheme) {
		return nil, errors.New("scheme mismatch")
	}

	index := that.indexOf(unit)
	if index == -1 {
		return nil, errors.New("unit not found in scheme")
	}

	for i := index + 1; i < len(that.items); i++ {
		if quant.items[i].quantity != 0 {
			return nil, fmt.Errorf("Can't encode to unit: %s: unit %s is not zero", unit, quant.items[i].unit)
		}
	}

	scale := int64(1)
	var quantity int64
	for i := index; i >= 0; i-- {
		quantity += scale * quant.items[i].quantity
		scale *= that.items[i].quantity
	}

	return &Quant{quantity: quantity, unit: unit}, nil
}

func (that *Scheme) normalize(quant []*Quant) ([]*Quant, error) {
	var used int
	res := make([]*Quant, 0, len(that.items))
	for _, item := range that.items {
		index := indexOf(quant, item.unit)
		if index == -1 {
			res = append(res, &Quant{quantity: 0, unit: item.unit})
			continue
		}
		res = append(res, quant[index])
		used++
	}

	if used != len(quant) {
		return nil, errors.New("not all units are in scheme")
	}

	return res, nil
}

func (that *Scheme) MarshalJSON() ([]byte, error) {
	type Data struct {
		Primary Unit     `json:"primary,omitempty" yaml:"primary,omitempty"`
		Items   []*Quant `json:"items" yaml:"items"`
	}

	return json.Marshal(Data{Primary: that.primary, Items: that.items})
}

func (that *Scheme) UnmarshalJSON(data []byte) error {
	if that == nil {
		return errors.New("scheme is nil")
	}

	var source struct {
		Primary Unit     `json:"primary,omitempty" yaml:"primary,omitempty"`
		Items   []*Quant `json:"items" yaml:"items"`
	}

	if err := json.Unmarshal(data, &source); err != nil {
		return err
	}

	that.primary = source.Primary
	that.items = source.Items
	return nil
}

// ParseQuantity parses a quantity string into a Quantity object.
func (that *Scheme) ParseQuantity(raw QuantString) (*Quantity, error) {
	items := parseQuantString(raw)
	norm, err := that.normalize(items)
	if err != nil {
		return nil, err
	}

	qq := &Quantity{scheme: that, items: norm}
	qq.Normalize()
	return qq, nil
}

// Primary returns the primary unit of the scheme.
func (that *Scheme) Primary() Unit {
	if that.primary == "" {
		return that.items[0].unit
	}

	return that.primary
}

// Atoms returns the unit of the last item in the scheme.
func (that *Scheme) Atoms() Unit {
	if len(that.items) == 0 {
		return ""
	}

	return that.items[len(that.items)-1].unit
}

// Items returns the list of items in the scheme.
func (that *Scheme) Items() []*Quant {
	return that.items
}

// Zero creates a new quantity with zero value in the scheme.
func (that *Scheme) Zero() *Quant {
	return &Quant{quantity: 0, unit: that.Atoms()}
}

// New creates a new quantity with the same scheme as this one.
func (that *Scheme) New() *Quantity {
	items := make([]*Quant, len(that.items))
	for i, item := range that.items {
		items[i] = &Quant{unit: item.unit, quantity: 0}
	}

	return &Quantity{
		scheme: that,
		items:  items,
	}
}

// IsEqual checks if two schemes are equal.
func (that *Scheme) IsEqual(other *Scheme) bool {
	if that == nil && other == nil {
		return true
	}
	if that == nil || other == nil {
		return false
	}
	if len(that.items) != len(other.items) {
		return false
	}
	if that.primary != other.primary {
		return false
	}

	for i, item := range that.items {
		if !item.IsEqual(other.items[i]) {
			return false
		}
	}

	return true
}

// Ratio calculates the ratio between two units in the scheme.
func (that *Scheme) Ratio(src, dst Unit) (res decimal.Decimal, err error) {
	if src == dst {
		return decimal.NewFromInt(1), nil
	}

	index1 := that.indexOf(src)
	if index1 == -1 {
		return res, errors.New("unit not found in scheme")
	}

	index2 := that.indexOf(dst)
	if index2 == -1 {
		return res, errors.New("unit not found in scheme")
	}

	if index1 > index2 {
		scale := int64(1)
		for i := index2; i <= index1; i++ {
			scale *= that.items[i].quantity
		}
		return decimal.NewFromInt(1).Div(decimal.NewFromInt(int64(scale))), nil
	}

	scale := int64(1)
	for i := index1; i <= index2; i++ {
		scale *= that.items[i].quantity
	}
	return decimal.NewFromInt(scale), nil
}

func indexOf(quant []*Quant, unit Unit) int {
	for i, item := range quant {
		if item.unit == unit {
			return i
		}
	}

	return -1
}

// ParseScheme parse scheme from string
func ParseScheme(raw SchemeString) (*Scheme, error) {
	primary, quantString := splitSchemeString(raw)

	quant := parseQuantString(quantString)
	if len(quant) == 0 {
		return nil, errors.New("empty scheme")
	}

	quant[0].quantity = 1
	s := &Scheme{items: quant, primary: primary}
	if primary == "" {
		s.primary = s.items[0].unit
	} else {
		index := s.indexOf(primary)
		if index == -1 {
			return nil, fmt.Errorf("primary unit %s not found in scheme", primary)
		}
	}

	return s, nil
}

// NewScheme creates a new scheme with the given quantities
func NewScheme(primary Unit, quant ...*Quant) (*Scheme, error) {
	if len(quant) == 0 {
		return nil, errors.New("empty scheme")
	}
	scheme := &Scheme{items: quant}
	if primary == "" {
		scheme.primary = scheme.items[0].unit
	} else {
		index := scheme.indexOf(primary)
		if index == -1 {
			return nil, fmt.Errorf("primary unit %s not found in scheme", primary)
		}
	}
	return scheme, nil
}

func splitSchemeString(raw SchemeString) (primary Unit, quantString QuantString) {
	s := strings.TrimSpace(string(raw))
	if len(s) == 0 {
		return "", ""
	}

	parts := strings.SplitN(s, "::", 2)
	if len(parts) == 1 {
		return "", QuantString(parts[0])
	}

	return Unit(parts[0]), QuantString(parts[1])
}
