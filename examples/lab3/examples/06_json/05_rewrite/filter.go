package main

import (
	"encoding/json"
	"errors"
)

type SingleFilter struct {
	A        float64        `json:"first"`
	B        float64        `json:"second"`
	Operator SingleOperator `json:"operator"`
	Result   bool           `json:"result"`
}

func (f *SingleFilter) UnmarshalJSON(data []byte) error {
	var tmp = struct {
		A        float64        `json:"first"`
		B        float64        `json:"second"`
		Operator SingleOperator `json:"operator"`
	}{}
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	f.A = tmp.A
	f.B = tmp.B
	f.Operator = tmp.Operator
	switch tmp.Operator {
	case Equal:
		f.Result = tmp.A == tmp.B
	case NotEqual:
		f.Result = tmp.A != tmp.B
	default:
		return errors.New("invalid operator")
	}
	return nil
}

type MultiFilter struct {
	Filters  []SingleFilter `json:"filters"`
	Operator MultiOperator  `json:"operator"`
	Result   bool           `json:"-"`
}

func (f *MultiFilter) UnmarshalJSON(data []byte) error {
	var tmp = struct {
		Filters  []SingleFilter `json:"filters"`
		Operator MultiOperator  `json:"operator"`
	}{}

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	f.Filters = tmp.Filters
	f.Operator = tmp.Operator

	switch tmp.Operator {
	case And:
		f.Result = true
		for _, filter := range tmp.Filters {
			f.Result = f.Result && filter.Result
		}
	case Or:
		f.Result = false
		for _, filter := range tmp.Filters {
			f.Result = f.Result || filter.Result
		}
	default:
		return errors.New("invalid operator")
	}
	return nil
}
