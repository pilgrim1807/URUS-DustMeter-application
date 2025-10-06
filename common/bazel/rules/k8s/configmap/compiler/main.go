// Package main provides a k8s config map compiler executable.
// It takes a list of pairs `NAME_IN_YAML:INPUT_FILE_PATH` to include in the
// configmap, k8s metadata: configmap name and namespace, and an output file
// path.
package main

import (
	"flag"
	"log"
)

func main() {
	params := compileParams{
		InputsMap: inputsMap{},
	}

	flag.StringVar(&params.K8sName, "k8s-name", "", "k8s name")
	flag.StringVar(&params.K8sNamespace, "k8s-namespace", "", "k8s namespace")
	flag.Var(&params.InputsMap, "i", "pairs of `NAME_IN_YAML:INPUT_PATH`")
	flag.StringVar(&params.OutputFile, "o", "", "output file path")
	flag.Parse()

	log.Printf("Running compiler with params: %+v\n", params)

	err := compile(params)
	if err != nil {
		panic(err)
	}
}
