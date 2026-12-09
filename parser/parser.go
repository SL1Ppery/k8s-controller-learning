package parser

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"k8s.io/apimachinery/pkg/util/yaml"

	"k8s-controller/factory"
	"k8s-controller/k8sinterface"
)

// Parser 读取 YAML/JSON 文件，按 kind 造出对应资源，返回资源列表。
//
// 一份 YAML 会经历四次类型转换：
//
//	[]byte → map[string]any → []byte(JSON) → *Pod → []Resource
//
// 为什么要绕一圈 JSON？因为 encoding/json 的 tag 和反射能力最完善，
// 而 YAML 库只负责"把 YAML 变成通用 map"。
// 这也正是真实 k8s 的 UniversalDeserializer 的思路。
func Parser(filename string, registry *factory.Registry) ([]k8sinterface.Resource, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", filename, err)
	}

	// bytes.NewReader 避免 strings.NewReader(string(data)) 那次多余拷贝。
	decoder := yaml.NewYAMLOrJSONDecoder(bytes.NewReader(data), 4096)

	var resources []k8sinterface.Resource
	for {
		var raw map[string]any
		err := decoder.Decode(&raw)

		// 多文档的结束标志是 io.EOF，必须和"真正的错误"区分开。
		// 上一个项目写的是 if err != nil { break }，
		// 结果语法错误也会被当成正常结束。
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("decode: %w", err)
		}

		// 文件末尾多余的 --- 会解出 nil，直接跳过。
		if raw == nil {
			continue
		}

		kind, _ := raw["kind"].(string)
		if kind == "" {
			continue
		}

		obj := registry.Create(kind)
		if obj == nil {
			return nil, fmt.Errorf("unsupported kind %q", kind)
		}

		payload, err := json.Marshal(raw)
		if err != nil {
			return nil, fmt.Errorf("marshal %s: %w", kind, err)
		}
		if err := json.Unmarshal(payload, obj); err != nil {
			return nil, fmt.Errorf("unmarshal %s: %w", kind, err)
		}

		resources = append(resources, obj)
	}

	return resources, nil
}
