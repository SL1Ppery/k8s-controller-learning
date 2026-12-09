package resource

import (
	"fmt"

	"k8s-controller/k8sinterface"
)

// PodTemplate 描述"新建 Pod 时套用的模板"。
// 真实定义里还包含 containers、volumes 等，属于 PodSpec。
type PodTemplate struct {
	Metadata Metadata `json:"metadata"`
}

type ReplicaSetSpec struct {
	Replicas int           `json:"replicas"`
	Selector LabelSelector `json:"selector"`
	Template PodTemplate   `json:"template"`
}

// ReplicaSetStatus 由控制器维护，表示"当前实际有多少个 Pod"。
// 注意它和 Spec.Replicas（期望值）是两个字段，这正是 Reconcile 的比较对象。
type ReplicaSetStatus struct {
	Replicas      int `json:"replicas"`
	ReadyReplicas int `json:"readyReplicas"`
}

type ReplicaSet struct {
	APIVersion string           `json:"apiVersion"`
	Kind       string           `json:"kind"`
	Metadata   Metadata         `json:"metadata"`
	Spec       ReplicaSetSpec   `json:"spec"`
	Status     ReplicaSetStatus `json:"status"`
}

func (rs *ReplicaSet) GetKind() string      { return rs.Kind }
func (rs *ReplicaSet) GetName() string      { return rs.Metadata.Name }
func (rs *ReplicaSet) GetNamespace() string { return rs.Metadata.Namespace }

func (rs *ReplicaSet) GetInfo() {
	fmt.Printf("%-12s %-20s %-12s desired=%d current=%d\n",
		rs.Kind, rs.Metadata.Name, rs.Metadata.Namespace, rs.Spec.Replicas, rs.Status.Replicas)
}

func NewReplicaSet() k8sinterface.Resource { return &ReplicaSet{} }
