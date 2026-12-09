package resource

// Metadata 是所有 Kubernetes 资源共有的元数据。
//
// 注意：YAML 里的 labels 必须写在 metadata 下面。
// 如果写在顶层，encoding/json 会静默丢弃（不会报错），
// 这是上一个项目踩过的坑。
type Metadata struct {
	Name      string            `json:"name"`
	Namespace string            `json:"namespace"`
	Labels    map[string]string `json:"labels"`
}

// Status 表示"实际状态"，由控制器写入。
// 与之对应的 Spec 表示"期望状态"，由用户写入。
// 真实 k8s 通过 status 子资源把两者分开，这里先用同一条链路模拟。
type Status struct {
	Phase string `json:"phase"`
}

// LabelSelector 是 k8s LabelSelector 的简化版。
// 真实定义里还有 MatchExpressions，这里只保留最常用的 MatchLabels。
type LabelSelector struct {
	MatchLabels map[string]string `json:"matchLabels"`
}
