package errs

import (
	"fmt"
	"strings"
)

type Field struct {
	Key   string
	Value interface{}
}

type AppError struct {
	Code    string
	Message string
	Err     error
	Fields  []Field
}

func (e *AppError) Error() string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("code=%s message=%s", e.Code, e.Message))
	for _, f := range e.Fields {
		b.WriteString(fmt.Sprintf(" %s=%v", f.Key, f.Value))
	}
	if e.Err != nil {
		b.WriteString(fmt.Sprintf(" | cause=%v", e.Err))
	}
	return b.String()
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(code, message string, args ...interface{}) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Fields:  parseFields(args...),
	}
}

func Wrap(err error, code, message string, args ...interface{}) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
		Fields:  parseFields(args...),
	}
}

func parseFields(args ...interface{}) []Field {
	var fs []Field
	for i := 0; i+1 < len(args); i += 2 {
		key, ok := args[i].(string)
		if !ok {
			continue
		}
		fs = append(fs, Field{Key: key, Value: args[i+1]})
	}
	return fs
}
