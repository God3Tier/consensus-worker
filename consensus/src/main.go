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

	consensus := consensus.New()
	err = consensus.InitBatch(testFile.Tasks)

	if err != nil {
		panic(err)
	}

	fmt.Println("INIT"); 
	
	for id, node := range consensus.Schdeule.Nodes {
		fmt.Printf("Node: %s\n", id)
		fmt.Printf("Dependencies: %+v\n", node.Dependencies)
		fmt.Printf("Dependents: %+v\n", node.Dependent)
	}

	fmt.Printf("\n\nEXECUTABLE NODES 1\n\n")

	executable_nodes, err := consensus.RegisterCompletedNode("")
	if err != nil {
		panic(err)
	}
	for _, node := range executable_nodes {
		fmt.Printf("Node: %s\n", node.Name)
		fmt.Printf("Dependencies: %+v\n", node.Dependencies)
		fmt.Printf("Dependents: %+v\n", node.Dependent)
	}

	fmt.Println("\n\nSTATE\n\n")

	for id, node := range consensus.Schdeule.Nodes {
		fmt.Printf("Node: %s\n", id)
		fmt.Printf("Dependencies: %+v\n", node.Dependencies)
		fmt.Printf("Dependents: %+v\n", node.Dependent)
	}

	fmt.Printf("\n\nEXECUTABLE NODES 2\n\n")

	for _, node := range executable_nodes {
		temp, err := consensus.RegisterCompletedNode(node.Name)
		if err != nil {
			panic(err)
		}
		for _, node := range temp {
			fmt.Printf("Node: %s\n", node.Name)
			fmt.Printf("Dependencies: %+v\n", node.Dependencies)
			fmt.Printf("Dependents: %+v\n", node.Dependent)
		}
		executable_nodes = temp
	}
}
