package io

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

// LoadFile 从磁盘加载并解析算例 JSON。
//
// 文件不存在、读取失败、JSON 语法错误或结构不合法时返回 error；
// 加载阶段只做解析与默认值填充，物理校验在 Validate 完成。
// 所有 error 都由调用方透出到 CLI stderr。
func LoadFile(path string) (*Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("io: 读取算例文件 %s 失败: %w", path, err)
	}
	doc, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("io: 解析算例 %s 失败: %w", path, err)
	}
	return doc, nil
}

// LoadStdin 从标准输入读取并解析算例 JSON。
//
// CLI 约定文件路径为 "-" 时走本路径，便于管道输入：
//
//	cat example/coated-km.json | cp-atten profile -
func LoadStdin(r io.Reader) (*Document, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("io: 读取标准输入失败: %w", err)
	}
	doc, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("io: 解析标准输入失败: %w", err)
	}
	return doc, nil
}

// Parse 解析一段 JSON 字节为算例文档。
//
// JSON 语法错误会附带位置信息（行/列）。空输入按语法错误处理。
func Parse(data []byte) (*Document, error) {
	if len(data) == 0 {
		return nil, errors.New("io: 空输入，没有可解析的 JSON")
	}
	var doc Document
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	return &doc, nil
}

// ParseDocument 是 Parse 的别名，供内部调用方语义化引用。
func ParseDocument(data []byte) (*Document, error) {
	return Parse(data)
}

// RawError 返回底层 JSON 错误的简明描述，供 CLI 展示。
func RawError(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
