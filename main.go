package main

import (
	"fmt"
	"gophers/examples"
)

func main() {
	str := &examples.StrProcessor{}
	strOutput, err := examples.Workflow(
		str.Get,
		str.Processor,
	)
	if err != nil {
		return
	}
	fmt.Println(*strOutput)

	intProc := &examples.IntProcessor{}
	intOutput, err := examples.Workflow(
		intProc.Get,
		intProc.Processor,
	)
	if err != nil {
		return
	}
	fmt.Println(*intOutput)

	mockedOutput, err := examples.Workflow(
		func() []int {
			return []int{5, 5, 5, 5}
		},
		intProc.Processor,
	)
	if err != nil {
		return
	}
	fmt.Println(*mockedOutput)
}
