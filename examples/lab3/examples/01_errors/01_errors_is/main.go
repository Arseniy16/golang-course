package main

import (
	"errors"
	"fmt"
)

var (
	internalError         = errors.New("internal error")
	invalidArgumentsError = errors.New("invalid arguments")
	answerToEverything    = fmt.Errorf("XLII: %w", invalidArgumentsError)
)

var httpErrorsWrap = map[error]int64{
	nil:                   200,
	invalidArgumentsError: 400,
	internalError:         500,
}

var rpcErrorsWrap = map[error]int64{
	nil:                   0,
	invalidArgumentsError: 3,
	internalError:         5,
}

var currentWrap = httpErrorsWrap

func wrapper(err error, wrapMap map[error]int64) int64 {
	for e, code := range wrapMap {
		if errors.Is(err, e) {
			return code
		}
	}
	panic("unexpected error")

}

type SomeNetError struct {
	Code    int64
	Message string
}

func handler(expected int64, calculated int64) *SomeNetError {
	var err error
	switch {
	case expected == 42:
		err = fmt.Errorf("answer to everyting: %w", answerToEverything)
	case expected < 0:
		err = fmt.Errorf("invalid input: %w", invalidArgumentsError)
	case expected != calculated:
		err = fmt.Errorf("invalid result: %w", internalError)
	default:
		err = nil
	}
	code := wrapper(err, currentWrap)
	if err != nil {
		return &SomeNetError{
			Code:    code,
			Message: err.Error(),
		}
	}
	fmt.Printf("result code: %d\n", code)
	return nil
}

func main() {
	fmt.Printf("result code: %v\n", handler(42, 3))
}
