package types

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/adverax/library/types/convert"
)

type JsonType struct {
}

func (that *JsonType) Is(value interface{}) bool {
	switch value.(type) {
	case json.RawMessage:
	default:
		return false
	}

	return true
}

func (that *JsonType) Get(ctx context.Context, getter Getter, name string, defVal json.RawMessage) (res json.RawMessage, err error) {
	return GetJsonProperty(ctx, getter, name, defVal)
}

func (that *JsonType) TryCast(value interface{}) (json.RawMessage, bool) {
	return convert.ConvertToJson(value)
}

func (that *JsonType) Cast(v interface{}, defaults json.RawMessage) json.RawMessage {
	if vv, ok := that.TryCast(v); ok {
		return vv
	}
	return defaults
}

// GetJsonProperty is helper for get duration property from the getter
func GetJsonProperty(
	ctx context.Context,
	getter Getter,
	name string,
	defVal json.RawMessage,
) (res json.RawMessage, err error) {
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

	res, ok := Type.Json.TryCast(val)
	if ok {
		return res, nil
	}

	return nil, fmt.Errorf("can not convert value %v into duration with key %q", val, name)
}
