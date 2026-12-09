package k8sinterface

// Resource 是所有 Kubernetes 资源的最小公共接口。
//
// 三个要点：
//  1. 接口是隐式实现的：不需要写 implements，方法签名对上就算。
//  2. 本项目所有实现都用指针接收者，所以满足接口的是 *Pod，而不是 Pod。
//  3. 接口只暴露"消费者需要的行为"，不暴露字段。
type Resource interface {
	GetKind() string
	GetName() string
	GetNamespace() string
	GetInfo()
}

// TODO(stage 3)：在这里补上 Controller 接口。
//
//	type Controller interface {
//		Handle(key string) error
//	}
//
// 现在先不加，是因为还没想好 key 的格式和错误的处理方式。
// 接口应该由"使用方"定义，而不是提前猜。
