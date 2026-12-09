package factory

import "k8s-controller/k8sinterface"

// Creator 是一个"能造出空资源"的函数。
// 用函数类型而不是 interface，是 Go 里最常见的注册表写法。
type Creator func() k8sinterface.Resource

// Registry 保存 kind → 构造函数 的映射。
//
// 它对应真实 k8s 的 scheme：
//
//	scheme.AddKnownTypes(gv, &Pod{}, &Deployment{})
//	scheme.New(gvk) → 空白对象，交给 decoder 填充
type Registry struct {
	creators map[string]Creator
}

func NewRegistry() *Registry {
	return &Registry{creators: make(map[string]Creator)}
}

func (r *Registry) Register(kind string, creator Creator) {
	r.creators[kind] = creator
}

// Create 返回一个空对象；未知 kind 返回 nil。
// 注意：返回的是接口值，底层是 *Pod 这样的指针，
// 这样才能交给 json.Unmarshal 填充。
func (r *Registry) Create(kind string) k8sinterface.Resource {
	creator, ok := r.creators[kind]
	if !ok {
		return nil
	}
	return creator()
}
