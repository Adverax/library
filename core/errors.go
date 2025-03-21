package core

import "errors"

var (
	ErrNoMatch  = errors.New("No match")
	ErrAbort    = errors.New("Abort")
	ErrContinue = errors.New("Continue")
)
