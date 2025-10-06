package main

import (
	"fmt"
	"strings"
)

type inputsMap map[string]string

func (i *inputsMap) String() string {
	return fmt.Sprintf("%+v", *i)
}

func (i *inputsMap) Set(value string) error {
	parts := strings.Split(value, ":")
	if len(parts) != 2 {
		return fmt.Errorf("input item must consist of NAME_IN_YAML:INPUT_PATH, but was: '%v'", value)
	}

	nameInYaml, filePath := parts[0], parts[1]

	if _, exists := (*i)[nameInYaml]; exists {
		return fmt.Errorf("duplicate NAME_IN_YAML: '%v'", nameInYaml)
	}

	(*i)[nameInYaml] = filePath

	return nil
}
