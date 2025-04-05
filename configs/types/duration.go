package configTypes

import (
	"context"
	"encoding/json"
	"github.com/adverax/library/configs"
	"gopkg.in/yaml.v3"
	"reflect"
	"time"
)

type Duration interface {
	Get(ctx context.Context) (time.Duration, error)
}

type DurationField struct {
	value time.Duration
}

func (that *DurationField) MarshalJSON() ([]byte, error) {
	return json.Marshal(that.value.String())
}

func (that *DurationField) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	duration, err := time.ParseDuration(str)
	if err != nil {
		return err
	}
	that.value = duration
	return nil
}

func (that *DurationField) MarshalYAML() (interface{}, error) {
	return that.value.String(), nil
}

func (that *DurationField) UnmarshalYAML(value *yaml.Node) error {
	var str string
	if err := value.Decode(&str); err != nil {
		return err
	}

	duration, err := time.ParseDuration(str)
	if err != nil {
		return err
	}

	that.value = duration
	return nil
}

func (that *DurationField) Get(ctx context.Context) (time.Duration, error) {
	return that.value, nil
}

func (that *DurationField) Set(ctx context.Context, value time.Duration) error {
	that.value = value
	return nil
}

func (that *DurationField) Let(ctx context.Context, value time.Duration) error {
	that.value = value
	return nil
}

func (that *DurationField) String() string {
	return that.value.String()
}

func NewDuration(value time.Duration) *DurationField {
	return &DurationField{value: value}
}

type DurationTypeHandler struct {
	configs.DurationTypeHandler
}

func (that *DurationTypeHandler) Get(ctx context.Context, field interface{}) (interface{}, error) {
	if f, ok := field.(Duration); ok {
		return f.Get(ctx)
	}

	return nil, nil
}

func init() {
	configs.RegisterHandler(reflect.TypeOf((*configs.Duration)(nil)).Elem(), &DurationTypeHandler{})
}
