package core

import (
	"encoding/json"
	"errors"
	"fmt"
)

const (
	ErrDelimiter = "::"
)

type infoError struct {
	Level   string `json:"level"`
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// LoError - Low-level error
type LoError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func NewLoError(code int, message string) *LoError {
	return &LoError{
		Code:    code,
		Message: message,
	}
}

func (that *LoError) Error() string {
	err := infoError{
		Level:   "low",
		Code:    that.Code,
		Message: that.Message,
	}
	data, _ := json.Marshal(err)
	return string(data)
}

// HiError - High-level error
type HiError struct {
	Code    int    `json:"code"`    // Error code
	Message string `json:"message"` // High-level message
	LoError error  `json:"lo_error,omitempty"`
}

func NewHiError(code int, message string, err error) *HiError {
	return &HiError{
		Code:    code,
		Message: message,
		LoError: err,
	}
}

func (that *HiError) Error() string {
	err := infoError{
		Level:   "High",
		Code:    that.Code,
		Message: that.Message,
	}
	data, _ := json.Marshal(err)
	return string(data) + "::" + that.LoError.Error()
}

func (that *HiError) Unwrap() error {
	return errors.Unwrap(that.LoError)
}

func UnwrapHiError(err error) *HiError {
	for e := err; e != nil; e = errors.Unwrap(e) {
		if e, ok := e.(*HiError); ok {
			return e
		}
	}
	return nil
}

func UnwrapLoError(err error) *LoError {
	for e := err; e != nil; e = errors.Unwrap(e) {
		if e, ok := e.(*LoError); ok {
			return e
		}
	}
	return nil
}

func WrapError(msg string, err error) error {
	if err == nil {
		return nil
	}

	return fmt.Errorf("%s%s%w", msg, ErrDelimiter, err)
}

func Recover(err *error) {
	if r := recover(); r != nil {
		if e, ok := r.(error); ok {
			*err = e
		} else {
			*err = fmt.Errorf("%v", r)
		}
	}
}

var (
	ErrNoMatch  = errors.New("No match")
	ErrAbort    = errors.New("Abort")
	ErrContinue = errors.New("Continue")
)
