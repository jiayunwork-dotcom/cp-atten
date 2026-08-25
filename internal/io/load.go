package io

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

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

func ParseDocument(data []byte) (*Document, error) {
	return Parse(data)
}

func RawError(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
