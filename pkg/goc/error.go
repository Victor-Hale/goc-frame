package goc

import (
	"goc/internal/constants"
	"goc/resource/lang"
	"runtime"
	"strings"
)

type AppError struct {
	Op       string
	Err      error
	Code     constants.ErrorCode
	Type     constants.ErrorType
	HttpCode int
	Message  string
}

func (e *AppError) Error() string {
	return e.Op + ": " + e.Err.Error()
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func Wrap(err error, code constants.ErrorCode) error {
	errorInfo := code.GetErrorInfo()
	return &AppError{
		Op:       callerFuncName(2),
		Err:      err,
		Code:     code,
		Type:     errorInfo.Type,
		HttpCode: errorInfo.HTTPCode,
		Message:  lang.GetMessage(code, nil),
	}
}

func callerFuncName(skip int) string {
	pc, _, _, ok := runtime.Caller(skip)
	if !ok {
		return "unknown"
	}

	fn := runtime.FuncForPC(pc)
	if fn == nil {
		return "unknown"
	}

	fullName := fn.Name()
	parts := strings.Split(fullName, "/")
	return parts[len(parts)-1]
}
