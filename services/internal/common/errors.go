package common

import (
	"fmt"
	"strings"
)

var (
	ConfigValidateMessage = "validation config error:"
	EnvironmentError      = fmt.Errorf("environment is empty")
	OtlpDsnError          = fmt.Errorf("otlp dsn is empty")
	LlamaServerPathError  = fmt.Errorf("llama server binary not found at the configured path")
	LlamaModelPathError   = fmt.Errorf("llama model file not found at the configured path")
)

func GetCompositeError(msg string, errors []error) string {
	if len(errors) > 0 {
		msgs := []string{msg}
		for _, e := range errors {
			msgs = append(msgs, e.Error())
		}
		return strings.Join(msgs, "\n")
	}
	return msg
}

func MultiError(errs []error) string {
	if len(errs) == 0 {
		return ""
	}
	msgs := make([]string, 0, len(errs))
	for _, err := range errs {
		if err != nil {
			msgs = append(msgs, err.Error())
		}
	}
	return strings.Join(msgs, "\n")
}
