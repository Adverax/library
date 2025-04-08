package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Ошибки должны представляют собой цепочку ошибок, сформированную при помощи
// функции WrapError(msg, err).
// Ошибки бывают:
// 1. Ошибки низкого уровня - ошибки, которые произошли в результате
//    выполнения какого-либо действия. Например, ошибка открытия файла.
// 2. Ошибки высокого уровня  - ошибки, которые произошли в результате
//    выполнения какого-либо действия, но не являются ошибками низкого уровня. Например,
//    ошибка проведения чека. Ошибка низкого уровня может быть вложена в ошибку
//    высокого уровня. Например, ошибка открытия файла может быть вложена в ошибку
//    проведения чека.
// 3. Уточнения ошибки - любые дополнительные данные, которые могут быть
//    полезны для диагностики ошибки. Например, ошибка открытия файла может
//    содержать информацию о том, какой файл не удалось открыть. Или же это может
//    быть просто текстовое сообщение, поясняющее контекст ошибки.
//
// Конечному пользователю возвращается ошибка высокого уровня, которая содержит
// информацию о том, что произошло.
//
// В логи записывается текстовое представление ошибки, которое является
// цепочкой деталей. Отдельный элемент цепочки может быть:
// 1. JSON строкой, поясняющей ошибку.
// 2. Текстовым комментарием.
// Такой подход позволяет сохранить максимальную читаемость логов, а также
// возможность их обработки.
//
// Передача ошибок между сервисами.
// Ошибки должны быть сериализованы в JSON строку, которая содержит цепочку ошибок.
// MarshalError и UnmarshalError позволяют сериализовать и десериализовать ошибки.

const (
	ErrDelimiter = "~~"
)

type ErrorLevel int

const (
	ErrorLevelNone ErrorLevel = iota
	ErrorLevelLow
	ErrorLevelHigh
)

type Error struct {
	Level   ErrorLevel `json:"level,omitempty"`
	Code    int        `json:"code,omitempty"`
	Message string     `json:"message"`
	details error
}

// NewError is constructor for creating a new error.
func NewError(level ErrorLevel, code int, message string, details error) *Error {
	return &Error{
		Level:   level,
		Code:    code,
		Message: message,
		details: details,
	}
}

// Error returns the string representation of the error.
func (that *Error) Error() string {
	if that.Level == ErrorLevelNone {
		return that.Message
	}
	data, _ := json.Marshal(that)
	if that.details == nil {
		return string(data)
	}
	return string(data) + ErrDelimiter + that.details.Error()
}

// Unwrap returns the underlying error.
func (that *Error) Unwrap() error {
	return errors.Unwrap(that.details)
}

// WrapError wraps the error with a message.
func WrapError(msg string, err error) error {
	if err == nil {
		return nil
	}

	return fmt.Errorf("%s%s%w", msg, ErrDelimiter, err)
}

// UnwrapFirstError unwraps the first error in the chain that matches the specified level.
func UnwrapFirstError(err error, level ErrorLevel) *Error {
	for e := err; e != nil; e = errors.Unwrap(e) {
		if e, ok := e.(*Error); ok && e.Level == level {
			return e
		}
	}
	return nil
}

// UnwrapLastError unwraps the last error in the chain that matches the specified level.
func UnwrapLastError(err error, level ErrorLevel) *Error {
	var ee *Error
	for e := err; e != nil; e = errors.Unwrap(e) {
		if e, ok := e.(*Error); ok && e.Level == level {
			ee = e
		}
	}
	return ee
}

// Cause - returns the root cause of the error.
func Cause(err error) error {
	e := err
	for e != nil {
		err = e
		e = errors.Unwrap(err)
	}
	return err
}

// SplitError splits the error string into a slice of json.RawMessage.
func SplitError(err error) []json.RawMessage {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if msg == "" {
		return nil
	}

	var res []json.RawMessage
	list := strings.Split(msg, ErrDelimiter)
	for _, raw := range list {
		if raw == "" {
			continue
		}

		var msg json.RawMessage
		if err := json.Unmarshal([]byte(raw), &msg); err != nil {
			msg = []byte(fmt.Sprintf("%q", raw))
		}
		res = append(res, msg)
	}
	return res
}

// MarshalError marshals the error into a JSON byte slice.
func MarshalError(err error) ([]byte, error) {
	items := SplitError(err)
	return json.Marshal(items)
}

// UnmarshalError unmarshals the error from a JSON string.
func UnmarshalError(raw []byte) error {
	if len(raw) == 0 {
		return nil
	}

	var list []json.RawMessage
	if err := json.Unmarshal(raw, &list); err != nil {
		return WrapError("UnmarshalError", err)
	}

	var details error
	for i := len(list) - 1; i >= 0; i-- {
		details = parseError(list[i], details)
	}

	return details
}

func parseError(raw json.RawMessage, details error) error {
	if len(raw) == 0 {
		return details
	}

	var e Error
	if err := json.Unmarshal(raw, &e); err == nil {
		if e.Level == ErrorLevelNone {
			if e.Message == "" {
				return details
			}
			if details == nil {
				return errors.New(e.Message)
			}
			return WrapError(e.Message, details)
		}
		e.details = details
		return &e
	}

	var msg string
	if err := json.Unmarshal(raw, &msg); err != nil {
		return WrapError("UnmarshalError", err)
	}

	if details == nil {
		return errors.New(msg)
	}
	return WrapError(msg, details)
}

// Recover recovers from a panic and sets the error.
func Recover(err *error) {
	if r := recover(); r != nil {
		if e, ok := r.(error); ok {
			*err = e
		} else {
			*err = fmt.Errorf("%v", r)
		}
	}
}

// Check checks the errors and panics if any of them is not nil.
func Check(errors ...error) {
	for _, err := range errors {
		if err != nil {
			panic(err)
		}
	}
}

var (
	ErrNoMatch  = errors.New("No match")
	ErrAbort    = errors.New("Abort")
	ErrContinue = errors.New("Continue")
)
