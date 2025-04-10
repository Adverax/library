package quantity

import (
	"strconv"
	"strings"
)

// parseQuantString парсит строку с единицами измерения.
func parseQuantString(raw QuantString) []*Quant {
	s := strings.TrimSpace(string(raw))
	if len(s) == 0 {
		return nil
	}

	items := strings.Split(s, ",")
	var result []*Quant
	for _, item := range items {
		parts := strings.Split(item, "*")
		if len(parts) == 1 {
			unit := strings.TrimSpace(parts[0])
			result = append(result, &Quant{unit: Unit(unit), quantity: 1})
			continue
		}

		num := strings.TrimSpace(parts[0])
		if quantity, err := strconv.ParseInt(num, 10, 63); err == nil {
			unit := strings.TrimSpace(parts[1])
			result = append(result, &Quant{unit: Unit(unit), quantity: int(quantity)})
		}
	}

	return result
}
