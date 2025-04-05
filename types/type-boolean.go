package types

import (
	"context"
	"errors"
	"fmt"
	"github.com/adverax/library/types/convert"
)

type BooleanType struct{}

func (that *BooleanType) Is(value interface{}) bool {
	switch value.(type) {
	case bool:
	default:
		return false
	}

	return true
}

func (that *BooleanType) Get(ctx context.Context, getter Getter, name string, defVal bool) (res bool, err error) {
	return GetBooleanProperty(ctx, getter, name, defVal)
}

func (that *BooleanType) TryCast(value interface{}) (bool, bool) {
	return convert.ConvertToBoolean(value)
}

func (that *BooleanType) Cast(v interface{}, defaults bool) bool {
	if vv, ok := that.TryCast(v); ok {
		return vv
	}
	return defaults
}

// GetBooleanProperty is helper for get boolean property from the getter
func GetBooleanProperty(
	ctx context.Context,
	getter Getter,
	name string,
	defVal bool,
) (res bool, err error) {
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
	res, ok := Type.Boolean.TryCast(val)
	if ok {
		return
	}
	return false, fmt.Errorf("can not convert value %v into boolean with key %q", val, name)
}
