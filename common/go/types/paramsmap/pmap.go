package paramsmap

import (
	"os"

	"github.com/mitchellh/mapstructure"
	"github.com/pkg/errors"
	yaml "gopkg.in/yaml.v3"
)

// ParamsMap is a map to store processed yaml values
type ParamsMap map[string]any

// FromYAML decodes YAML data to ParamsMap
func FromYAML(data []byte) (ParamsMap, error) {
	res := ParamsMap{}
	err := yaml.Unmarshal(data, res)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to unmarhsal YAML")
	}

	return res, nil
}

// FromYAMLFile decodes YAML file to ParamsMap
func FromYAMLFile(filename string) (ParamsMap, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to read file")
	}

	return FromYAML(data)
}

// ToStruct fills out a structure with values from ParamMap
func (pm ParamsMap) ToStruct(target any) error {
	return pm.decodeStrict(target)
}

func (pm ParamsMap) decodeStrict(output interface{}) error {
	config := &mapstructure.DecoderConfig{
		Metadata:    nil,
		Result:      output,
		ErrorUnused: true,
		ErrorUnset:  true,
	}

	decoder, err := mapstructure.NewDecoder(config)
	if err != nil {
		return errors.Wrap(err, "failed to create mapstructure decoder")
	}

	return errors.Wrap(decoder.Decode(pm), "failed to decode mapped values")
}
