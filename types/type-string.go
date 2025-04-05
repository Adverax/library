package types

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/adverax/library/types/convert"
)

type StringType struct{}

func (that *StringType) Is(value interface{}) bool {
	switch value.(type) {
	case string:
	case json.Number:
	default:
		return false
	}

	return true
}

func (that *StringType) Get(ctx context.Context, getter Getter, name string, defVal string) (res string, err error) {
	return GetStringProperty(ctx, getter, name, defVal)
}

func (that *StringType) TryCast(value interface{}) (string, bool) {
	return convert.ConvertToString(value)
}

func (that *StringType) Cast(v interface{}, defaults string) string {
	if vv, ok := that.TryCast(v); ok {
		return vv
	}
	return defaults
}

// GetStringProperty is helper for get string property from the getter
func GetStringProperty(
	ctx context.Context,
	getter Getter,
	name string,
	defVal string,
) (res string, err error) {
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
	res, ok := Type.String.TryCast(val)
	if ok {
		return
	}
	return "", fmt.Errorf("can not convert value %v into string with key %q", val, name)
}
