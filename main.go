package main

import (
	"fmt"
	"os"

	"k8s-controller/factory"
	"k8s-controller/parser"
	"k8s-controller/resource"
)

// Stage 0：只做一件事——把 test.yaml 解析成资源对象并打印出来。
//
// 这一步证明"输入层"是通的。后面的所有能力都从这里往上加，
// 每加一层都能运行、都能验证。
func main() {
	// 1. 类型注册表：kind → 构造函数
	registry := factory.NewRegistry()
	registry.Register("Pod", resource.NewPod)
	registry.Register("Deployment", resource.NewDeployment)
	registry.Register("ReplicaSet", resource.NewReplicaSet)

	// 2. 解析 YAML（支持 --- 分隔的多文档）
	resources, err := parser.Parser("test.yaml", registry)
	if err != nil {
		fmt.Fprintln(os.Stderr, "parse:", err)
		os.Exit(1)
	}

	// 3. 先打印出来看看
	fmt.Printf("%-12s %-20s %-12s %s\n", "KIND", "NAME", "NAMESPACE", "INFO")
	for _, r := range resources {
		r.GetInfo()
	}

	// ---------------------------------------------------------------
	// 下面是接下来要自己写的部分，按顺序来，写完一个再写下一个。
	//
	// TODO(stage 1) 存储层：store.Store
	//   Create(r) error
	//   Get(kind, namespace, name) (Resource, error)
	//   Update(r) error
	//   Delete(kind, namespace, name) error
	//   List(kind, namespace) ([]Resource, error)
	//   验收：创建 → 读回 → 修改 → 删除，全部通过。
	//
	// TODO(stage 2) 事件与队列：event.Event / queue.Queue
	//   Queue.Add(key string)
	//   Queue.Get() (key string, shutdown bool)
	//   Queue.ShutDown()
	//   验收：同一个 key 连续 Add 100 次，只被处理 1 次；
	//         ShutDown 之后再 Add 不 panic。
	//
	// TODO(stage 3) 消费与分发：worker.Worker / controller.Manager
	//   验收：两个假控制器按 kind 收到各自的 key，程序能干净退出。
	//
	// TODO(stage 4) 调谐：Pod / ReplicaSet / Deployment 三个 Reconcile
	//   验收：重复调谐不产生额外写入；删除资源不 panic；
	//         状态真的不同才写回。
	//
	// TODO(stage 5) 接真实 k8s：client-go / informer / controller-runtime
	// ---------------------------------------------------------------
}
