package quantity

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestScheme_Parse(t *testing.T) {
	raw := SchemeString(`blister::box , 10*blister ,100*unit`)
	scheme, err := ParseScheme(raw)
	require.NoError(t, err)
	res := scheme.String()
	require.Equal(t, `blister::1*box,10*blister,100*unit`, res)
}

func TestScheme_MarshalJSON(t *testing.T) {
	raw := SchemeString(`blister::box , 10*blister ,100*unit`)
	scheme, err := ParseScheme(raw)
	require.NoError(t, err)
	data, err := scheme.MarshalJSON()
	require.NoError(t, err)

	expected := `{"primary":"blister","items":[{"quantity":1,"unit":"box"},{"quantity":10,"unit":"blister"},{"quantity":100,"unit":"unit"}]}`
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

	raw := SchemeString(`box , 10 * blister ,100 * unit`)
	scheme, err := ParseScheme(raw)
	require.NoError(t, err)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			q, err := scheme.Decode(&Quant{quantity: test.input, unit: "unit"})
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
			output: &Quant{quantity: 0, unit: "unit"},
		},
		{
			name:   "All slices are full",
			input:  `1*box,2*blister,34*unit`,
			output: &Quant{quantity: 1234, unit: "unit"},
		},
		{
			name:   "Only blister is full",
			input:  `2*blister`,
			output: &Quant{quantity: 200, unit: "unit"},
		},
	}

	raw := SchemeString(`box , 10 * blister ,100 * unit`)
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
		src    Unit
		dst    Unit
		result string
	}

	tests := []Test{
		{
			name:   "Convert to large unit",
			src:    "unit",
			dst:    "box",
			result: "0.001",
		},
		{
			name:   "Convert to small unit",
			src:    "box",
			dst:    "unit",
			result: "1000",
		},
	}

	raw := SchemeString(`box , 10 * blister ,100 * unit`)
	scheme, err := ParseScheme(raw)
	require.NoError(t, err)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := scheme.Convert(test.src, test.dst)
			require.NoError(t, err)
			assert.Equal(t, test.result, result.String())
		})
	}
}
