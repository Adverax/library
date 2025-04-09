package quantity

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestScheme_Parse(t *testing.T) {
	raw := QuantString(`box , 10*blisters ,100*units`)
	scheme, err := ParseScheme(raw)
	require.NoError(t, err)
	res := scheme.String()
	require.Equal(t, `1*box,10*blisters,100*units`, res)
}

func TestScheme_MarshalJSON(t *testing.T) {
	raw := QuantString(`box , 10*blisters ,100*units`)
	scheme, err := ParseScheme(raw)
	require.NoError(t, err)
	data, err := scheme.MarshalJSON()
	require.NoError(t, err)

	expected := `[{"amount":1,"unit":"box"},{"amount":10,"unit":"blisters"},{"amount":100,"unit":"units"}]`
	require.JSONEq(t, expected, string(data))
	var scheme2 Scheme
	err = scheme2.UnmarshalJSON(data)
	require.NoError(t, err)
	require.Equal(t, scheme.items, scheme2.items)
}

func TestScheme_Decode(t *testing.T) {
	type Test struct {
		name   string
		input  int
		output string
	}

	tests := []Test{
		{
			name:   "No slices are full",
			input:  0,
			output: "",
		},
		{
			name:   "All slices are full",
			input:  1234,
			output: `1*box,2*blister,34*unit`,
		},
		{
			name:   "Only blister is full",
			input:  200,
			output: `2*blister`,
		},
	}

	raw := QuantString(`box , 10 * blister ,100 * unit`)
	scheme, err := ParseScheme(raw)
	require.NoError(t, err)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			q, err := scheme.Decode(&Quant{amount: test.input, unit: "unit"})
			require.NoError(t, err)
			var actual string
			if test.output == "" {
				assert.Nil(t, q)
			} else {
				require.NotNil(t, q)
				actual = q.String()
			}
			assert.Equal(t, test.output, actual)
		})
	}
}

func TestScheme_Encode(t *testing.T) {
	type Test struct {
		name   string
		input  QuantString
		output *Quant
	}

	tests := []Test{
		{
			name:   "Zero",
			input:  "",
			output: &Quant{amount: 0, unit: "unit"},
		},
		{
			name:   "All slices are full",
			input:  `1*box,2*blister,34*unit`,
			output: &Quant{amount: 1234, unit: "unit"},
		},
		{
			name:   "Only blister is full",
			input:  `2*blister`,
			output: &Quant{amount: 200, unit: "unit"},
		},
	}

	raw := QuantString(`box , 10 * blister ,100 * unit`)
	scheme, err := ParseScheme(raw)
	require.NoError(t, err)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			qq, err := scheme.ParseQuantity(test.input)
			require.NoError(t, err)
			actual, err := scheme.Encode(qq, "unit")
			require.NoError(t, err)
			assert.Equal(t, test.output, actual)
		})
	}
}

func TestScheme_Convert(t *testing.T) {
	type Test struct {
		name   string
		src    *Quant
		to     Unit
		result float64
	}

	tests := []Test{
		{
			name:   "Convert to large unit",
			src:    &Quant{amount: 100, unit: "unit"},
			to:     "box",
			result: 0.1,
		},
		{
			name:   "Convert to small unit",
			src:    &Quant{amount: 1, unit: "box"},
			to:     "unit",
			result: 1000,
		},
	}

	raw := QuantString(`box , 10 * blister ,100 * unit`)
	scheme, err := ParseScheme(raw)
	require.NoError(t, err)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := scheme.Convert(test.src, test.to)
			require.NoError(t, err)
			assert.Equal(t, test.result, result)
		})
	}
}
