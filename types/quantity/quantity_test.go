package quantity

import (
	"encoding/json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestQuantity_Add(t *testing.T) {
	type Test struct {
		name   string
		quant  QuantString
		q      *Quant
		result string
	}
	tests := []*Test{
		{
			name:  "Add 1 unit without shift",
			quant: `box , 9 * blister ,90 * unit`,
			q: &Quant{
				quantity: 1,
				unit:     Unit("unit"),
			},
			result: `1*box,9*blister,91*unit`,
		},
		{
			name:  "Add 12 unit with shift",
			quant: `box , 9 * blister ,90 * unit`,
			q: &Quant{
				quantity: 11,
				unit:     Unit("unit"),
			},
			result: `2*box,1*unit`,
		},
	}
	scheme, err := ParseScheme(`box , 10 * blister ,100 * unit`)
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			quant, err := scheme.ParseQuantity(tt.quant)
			require.NoError(t, err)
			err = quant.Add(tt.q)
			require.NoError(t, err)
			s := quant.String()
			assert.Equal(t, tt.result, s)
		})
	}
}

func TestQuantity_Sub(t *testing.T) {
	type Test struct {
		name   string
		quant  QuantString
		q      *Quant
		result string
	}
	tests := []*Test{
		{
			name:  "Sub 1 unit without shift",
			quant: `box , 9 * blister ,90 * unit`,
			q: &Quant{
				quantity: 1,
				unit:     Unit("unit"),
			},
			result: `1*box,9*blister,89*unit`,
		},
		{
			name:  "Sub 91 unit with shift",
			quant: `box , 9 * blister ,90 * unit`,
			q: &Quant{
				quantity: 91,
				unit:     Unit("unit"),
			},
			result: `1*box,8*blister,99*unit`,
		},
	}
	scheme, err := ParseScheme(`box , 10 * blister ,100 * unit`)
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			quant, err := scheme.ParseQuantity(tt.quant)
			require.NoError(t, err)
			err = quant.Sub(tt.q)
			require.NoError(t, err)
			s := quant.String()
			assert.Equal(t, tt.result, s)
		})
	}
}

func TestQuantity_MarshalJSON(t *testing.T) {
	type Test struct {
		name  string
		quant QuantString
	}
	tests := []*Test{
		{
			name:  "Full quantity",
			quant: `1*box,9*blister,90*unit`,
		},
		{
			name:  "Blisters only quantity",
			quant: `9*blister`,
		},
	}
	scheme, err := ParseScheme(`box , 10 * blister ,100 * unit`)
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			quant, err := scheme.ParseQuantity(tt.quant)
			require.NoError(t, err)
			data, err := json.Marshal(quant)
			require.NoError(t, err)
			quant2 := scheme.New()
			err = json.Unmarshal(data, quant2)
			require.NoError(t, err)
			assert.Equal(t, tt.quant, QuantString(quant2.String()))
		})
	}
}

func TestQuantity_Decimal2(t *testing.T) {
	scheme, err := ParseScheme(`box , 10 * blister ,100 * unit`)
	require.NoError(t, err)
	quant, err := scheme.ParseQuantity(`1*box,9*blister,90*unit`)
	require.NoError(t, err)
	d, err := quant.Decimal()
	require.NoError(t, err)
	val := d.String()
	assert.Equal(t, "1.99", val)
}

func TestQuantity_Decimal(t *testing.T) {
	scheme, err := ParseScheme(`box , 3 * blister`)
	require.NoError(t, err)
	quant, err := scheme.ParseQuantity(`1*blister`)
	require.NoError(t, err)
	d, err := quant.Decimal()
	require.NoError(t, err)
	val := d.String()
	assert.Equal(t, "0.3333333333333333", val)
}

func TestQuantity_Normalize(t *testing.T) {
	scheme, err := ParseScheme(`box , 3 * blister`)
	require.NoError(t, err)
	quant, err := scheme.ParseQuantity(`100*blister`)
	require.NoError(t, err)
	quant.Normalize()
	assert.Equal(t, "33*box,1*blister", quant.String())
}
