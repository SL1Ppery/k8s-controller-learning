package resource

import (
	"fmt"

	"k8s-controller/k8sinterface"
)

// DeploymentSpec 是用户声明的期望状态。
// 真实 k8s 里还有 selector、template、strategy 等字段，
// 等 Stage 4 写 Deployment 控制器时再补。
type DeploymentSpec struct {
	Replicas int `json:"replicas"`
}

type Deployment struct {
	APIVersion string         `json:"apiVersion"`
	Kind       string         `json:"kind"`
	Metadata   Metadata       `json:"metadata"`
	Spec       DeploymentSpec `json:"spec"`
	Status     Status         `json:"status"`
}

func (d *Deployment) GetKind() string      { return d.Kind }
func (d *Deployment) GetName() string      { return d.Metadata.Name }
func (d *Deployment) GetNamespace() string { return d.Metadata.Namespace }

func (d *Deployment) GetInfo() {
	fmt.Printf("%-12s %-20s %-12s desired=%d\n",
		d.Kind, d.Metadata.Name, d.Metadata.Namespace, d.Spec.Replicas)
}

func NewDeployment() k8sinterface.Resource { return &Deployment{} }
