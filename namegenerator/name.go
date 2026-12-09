package namegenerator

import (
	"fmt"
	"math/rand/v2"
)

// 真实 k8s 用 generateName + 5 位随机后缀生成 Pod 名，
// 这里保持同样的风格：nginx-replicaset-xxxxx。
const charset = "abcdefghijklmnopqrstuvwxyz0123456789"

func GenerateName(prefix string) string {
	suffix := make([]byte, 5)
	for i := range suffix {
		suffix[i] = charset[rand.IntN(len(charset))]
	}
	return fmt.Sprintf("%s-%s", prefix, string(suffix))
}
