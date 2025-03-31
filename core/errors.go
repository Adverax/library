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
// В логи записывается текстовое (сериализированное) представление ошибки, которое является
// цепочкой деталей. Отдельный элемент цепочки может быть:
// 1. JSON строкой, поясняющей ошибку.
// 2. Текстовым комментарием.
// Такой подход позволяет сохранить максимальную читаемость логов, а также
// возможность их обработки.
//
// Передача ошибок между сервисами.
// Ошибки должны быть сериализованы в JSON строку, которая содержит цепочку ошибок.

const (
	ErrDelimiter = "::"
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
	if that.Level >= ErrorLevelNone {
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

// ParseError parses the error string and returns the first error in the chain.
func ParseError(err string) error {
	if err == "" {
		return nil
	}

	list := strings.Split(err, ErrDelimiter)
	var details error
	for i := len(list) - 1; i >= 0; i-- {
		details = parseError(list[i], details)
	}

	return details
}

func parseError(text string, details error) error {
	var e Error
	if err := json.Unmarshal([]byte(text), &e); err != nil {
		if text == "" {
			return details
		}
		if details == nil {
			return errors.New(text)
		}
		return WrapError(text, details)
	}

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

var (
	ErrNoMatch  = errors.New("No match")
	ErrAbort    = errors.New("Abort")
	ErrContinue = errors.New("Continue")
)
