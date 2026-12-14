package main

import (
	"fmt"
	projectinit "spot_instrument_service/cmd/project_init"
)

func main() {
	if err := projectinit.SetupApplictaion(); err != nil {
		fmt.Println(err.Error())
	}
}
