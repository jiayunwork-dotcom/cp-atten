package io

import (
	"encoding/json"
	"fmt"
	"strings"
)

// jsonErrorText 从 JSON 解析错误提取人类可读的位置描述。
//
// encoding/json 的 SyntaxError 携带 Offset 与片段，这里把它转成
// "第 N 个字节附近" 的文案；非语法错误原样返回。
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

// asSyntaxError 报告 err 是否为 *json.SyntaxError 并取出。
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

// Short 返回去掉前缀 "io: " 后的错误文案，便于测试断言。
func Short(err error) string {
	if err == nil {
		return ""
	}
	text := err.Error()
	return strings.TrimPrefix(text, "io: ")
}

// Wrap 给错误追加调用场景前缀。
func Wrap(prefix string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", prefix, err)
}
