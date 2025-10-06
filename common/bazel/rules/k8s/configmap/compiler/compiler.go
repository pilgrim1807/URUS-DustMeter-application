package main

import (
	"os"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"
)

type configMap struct {
	APIVersion string            `yaml:"apiVersion"`
	Kind       string            `yaml:"kind"`
	Metadata   metadata          `yaml:"metadata"`
	Data       map[string]string `yaml:"data"`
}

type metadata struct {
	Name      string `yaml:"name"`
	Namespace string `yaml:"namespace"`
}

func newConfigMap(k8sName, k8sNamespace string, data map[string]string) configMap {
	return configMap{
		APIVersion: "v1",
		Kind:       "ConfigMap",
		Metadata: metadata{
			Name:      k8sName,
			Namespace: k8sNamespace,
		},
		Data: data,
	}
}

type compileParams struct {
	K8sName      string
	K8sNamespace string
	InputsMap    inputsMap
	OutputFile   string
}

func (p compileParams) Validate() error {
	return validation.ValidateStruct(
		&p,
		validation.Field(&p.K8sName, validation.Required),
		validation.Field(&p.K8sNamespace, validation.Required),
		validation.Field(&p.InputsMap, validation.Required),
		validation.Field(&p.OutputFile, validation.Required),
	)
}

func compile(params compileParams) error {
	if err := params.Validate(); err != nil {
		return errors.Wrapf(err, "invalid params")
	}

	data := map[string]string{}

	for nameInYaml, filePath := range params.InputsMap {
		bs, err := os.ReadFile(filePath)
		if err != nil {
			return errors.Wrapf(err, "read input file")
		}

		data[nameInYaml] = string(bs)
	}

	cm := newConfigMap(params.K8sName, params.K8sNamespace, data)

	f, err := os.Create(params.OutputFile)
	if err != nil {
		return errors.Wrapf(err, "create output file")
	}
	defer f.Close()

	enc := yaml.NewEncoder(f)
	enc.SetIndent(2)

	err = enc.Encode(cm)
	if err != nil {
		return errors.Wrapf(err, "encode yaml")
	}

	err = enc.Close()
	if err != nil {
		errors.Wrapf(err, "close encoder")
	}

	err = f.Close()
	if err != nil {
		errors.Wrapf(err, "close file")
	}

	return nil
}
