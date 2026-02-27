package main

import (
	"fmt"
	"gophers/examples"
)

func main() {
	str := &examples.StrProcessor{}
	intProc := &examples.IntProcessor{}

	strOutput, err := examples.ImportantProcess(
		str.Get,
		str.Processor,
	)

	if err != nil {
		return
	}
	fmt.Println(strOutput)

	intOutput, err := examples.ImportantProcess(
		intProc.Get,
		intProc.Processor,
	)
	if err != nil {
		return
	}

	mockedOutput, err := examples.ImportantProcess(
		func() []int {
			return []int{1, 2, 3}
		},
		intProc.Processor,
	)
	if err != nil {
		return
	}
	fmt.Println(intOutput)
	_ = mockedOutput
}
