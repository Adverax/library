package types

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/adverax/library/types/convert"
)

type IntegerType struct{}

func (that *IntegerType) Is(value interface{}) bool {
	switch value.(type) {
	case int:
	case int8:
	case int16:
	case int32:
	case int64:
	case uint:
	case uint8:
	case uint16:
	case uint32:
	case uint64:
	case json.Number:
	default:
		return false
	}

	return true
}

func (that *IntegerType) Get(ctx context.Context, getter Getter, name string, defVal int64) (res int64, err error) {
	return GetIntegerProperty(ctx, getter, name, defVal)
}

func (that *IntegerType) TryCast(value interface{}) (int64, bool) {
	return convert.ConvertToInt64(value)
}

func (that *IntegerType) Cast(v interface{}, defaults int64) int64 {
	if vv, ok := that.TryCast(v); ok {
		return vv
	}
	return defaults
}

// GetIntegerProperty is helper for get integer property from the getter
func GetIntegerProperty(
	ctx context.Context,
	getter Getter,
	name string,
	defVal int64,
) (res int64, err error) {
	val, err := getter.GetProperty(ctx, name)
	if err != nil {
		if errors.Is(err, GetErrNoMatch()) {
			return defVal, nil
		}
		return
	}
	if val == nil {
		return defVal, nil
	}
	res, ok := Type.Integer.TryCast(val)
	if ok {
		return
	}
	return 0, fmt.Errorf("can not convert value %v into integer with key %q", val, name)
}
