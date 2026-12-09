package resource

import (
	"fmt"

	"k8s-controller/k8sinterface"
)

// Pod 是最小调度单元。
// 这里刻意没有 Spec：Stage 5 之前，Pod 只需要名字、标签和状态。
type Pod struct {
	APIVersion string   `json:"apiVersion"`
	Kind       string   `json:"kind"`
	Metadata   Metadata `json:"metadata"`
	Status     Status   `json:"status"`
}

// 下面四个方法都用指针接收者。
// 结果是：只有 *Pod 满足 k8sinterface.Resource，Pod 值不满足。
func (p *Pod) GetKind() string      { return p.Kind }
func (p *Pod) GetName() string      { return p.Metadata.Name }
func (p *Pod) GetNamespace() string { return p.Metadata.Namespace }

func (p *Pod) GetInfo() {
	fmt.Printf("%-12s %-20s %-12s %-10s\n",
		p.Kind, p.Metadata.Name, p.Metadata.Namespace, p.Status.Phase)
}

// NewPod 是注册到 factory.Registry 的构造函数。
// 返回值是接口，保证调用方只能看到 Resource 的行为。
func NewPod() k8sinterface.Resource { return &Pod{} }
