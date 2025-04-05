package configTypes

import (
	"encoding/json"
	"gopkg.in/yaml.v3"
	"time"
)

type Duration struct {
	Value time.Duration
}

func (that *Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(that.Value.String())
}

func (that *Duration) UnmarshalJSON(data []byte) error {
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

func (that *Duration) MarshalYAML() (interface{}, error) {
	return that.Value.String(), nil
}

func (that *Duration) UnmarshalYAML(value *yaml.Node) error {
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

func (that *Duration) String() string {
	return that.Value.String()
}
