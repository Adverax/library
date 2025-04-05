package configTypes

import (
	"encoding/json"
	"gopkg.in/yaml.v3"
	"time"
)

type DurationField struct {
	Value time.Duration
}

func (that *DurationField) MarshalJSON() ([]byte, error) {
	return json.Marshal(that.Value.String())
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
	that.Value = duration
	return nil
}

func (that *DurationField) MarshalYAML() (interface{}, error) {
	return that.Value.String(), nil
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

	that.Value = duration
	return nil
}

func (that *DurationField) String() string {
	return that.Value.String()
}
