package main

import (
	"errors"
	"fmt"
)

var (
	baseError     = errors.New("base error")
	wrapper1Error = fmt.Errorf("wrapper 1 error: %w", baseError)
	wrapper2Error = fmt.Errorf("wrapper 2 error: %w", wrapper1Error)
	wrapper3Error = fmt.Errorf("wrapper 3 error: %w", wrapper2Error)
	wrapper4Error = fmt.Errorf("wrapper 4 error: %w", wrapper3Error)
)

func main() {
	var err = wrapper4Error
	for i := 0; ; i++ {
		err = errors.Unwrap(err)
		fmt.Printf("iter: %d, err: %v\n", i, err)
		if err == nil {
			break
		}
	}
}
