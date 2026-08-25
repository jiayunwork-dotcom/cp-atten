package io

import (
	"encoding/json"
	"fmt"
	"strings"
)

func jsonErrorText(err error) string {
	if err == nil {
		return ""
	}
	var syn *json.SyntaxError
	if ok := asSyntaxError(err, &syn); ok {
		return fmt.Sprintf("JSON 语法错误（第 %d 字节附近）: %s", syn.Offset, syn.Error())
	}
	return err.Error()
}

func asSyntaxError(err error, out **json.SyntaxError) bool {
	if err == nil || out == nil {
		return false
	}
	if syn, ok := err.(*json.SyntaxError); ok {
		*out = syn
		return true
	}
	return false
}

func Short(err error) string {
	if err == nil {
		return ""
	}
	text := err.Error()
	return strings.TrimPrefix(text, "io: ")
}

func Wrap(prefix string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", prefix, err)
}
