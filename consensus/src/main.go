package main

import (
	"consensus/src/consensus"
	"consensus/src/yamlmodel"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func main() {
	data, err := os.ReadFile("test.yaml")

	if err != nil {
		panic(err)
	}

	var testFile yamlmodel.YamlFile
	err = yaml.Unmarshal(data, &testFile)
	if err != nil {
		panic(err)
	}
	fmt.Printf("JOBS: %+v\n", testFile)

	consensus := consensus.New()
	err = consensus.InitBatch(testFile.Tasks)

	if err != nil {
		panic(err)
	}

	fmt.Printf("%#v\n", consensus)

	for id, node := range consensus.Schdeule.Nodes {
		fmt.Printf("Node: %s\n", id)
		fmt.Printf("Dependencies: %+v\n", node.Dependencies)
		fmt.Printf("Dependents: %+v\n", node.Dependent)
	}
}
