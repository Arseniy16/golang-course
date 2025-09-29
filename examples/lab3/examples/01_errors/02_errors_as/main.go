package main

import (
	"errors"
	"fmt"
)

type NetErr struct {
	Code int
	Msg  string
}

func (e *NetErr) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Msg)
}

type InternalErr struct {
	NetErr
	Func string
}

func calculateInternalError() error {
	return &NetErr{Code: 500, Msg: "internal error"}
}

func calculateInvalidArgumentError() error {
	return &InternalErr{NetErr: NetErr{Code: 400, Msg: "invalid argument"}, Func: "some()"}
}

func main() {
	internalErr := calculateInternalError()
	invalidArgumentErr := calculateInvalidArgumentError()
	someInternalWrap := fmt.Errorf("%w: wrapped error", internalErr)

	netErr := &NetErr{}
	fmt.Println(errors.As(internalErr, &netErr))
	fmt.Println(errors.As(invalidArgumentErr, &netErr))
	fmt.Println(errors.As(someInternalWrap, &netErr))
}
