package types

import (
	"context"
	"errors"
	"fmt"
	"github.com/adverax/library/types/convert"
	"reflect"
	"time"
)

type DurationType struct{}

func (that *DurationType) Is(value interface{}) bool {
	switch value.(type) {
	case time.Duration:
	case string:
	default:
		return false
	}

	return true
}

func (that *DurationType) Get(ctx context.Context, getter Getter, name string, defVal time.Duration) (res time.Duration, err error) {
	return GetDurationProperty(ctx, getter, name, defVal)
}

func (that *DurationType) TryCast(value interface{}) (time.Duration, bool) {
	return convert.ConvertToDuration(value)
}

func (that *DurationType) Cast(v interface{}, defaults time.Duration) time.Duration {
	if vv, ok := that.TryCast(v); ok {
		return vv
	}
	return defaults
}

// GetDurationProperty is helper for get duration property from the getter
func GetDurationProperty(
	ctx context.Context,
	getter Getter,
	name string,
	defVal time.Duration,
) (res time.Duration, err error) {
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
	res, ok := Type.Duration.TryCast(val)
	if ok {
		return
	}
	return 0, fmt.Errorf("can not convert value %v into duration with key %q", val, name)
}

func init() {
	convert.Register(
		reflect.TypeOf(time.Duration(0)),
		func(value interface{}) (reflect.Value, bool) {
			switch vv := value.(type) {
			case time.Duration:
				return reflect.ValueOf(vv), true
			case string:
				v, err := time.ParseDuration(vv)
				if err == nil {
					return reflect.ValueOf(v), true
				}
			}
			return reflect.Value{}, false
		},
	)
}
