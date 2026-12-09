# k8s-controller

从零手写一个简化版的 Kubernetes 控制器，目的是**先理解机制，再迁移到 client-go / controller-runtime**。

> 上一个项目 `basic` 是"边学语法边加功能"长出来的，层与层之间没有统一契约。
> 这个仓库从干净地基开始，按 Stage 逐层重建，每层都能独立运行和验收。

## 当前进度

- [x] **Stage 0 · 输入层**：资源模型 + YAML 多文档解析 + 类型注册表
- [ ] **Stage 1 · 存储层**：`store`（Create / Get / Update / Delete / List）
- [ ] **Stage 2 · 事件与队列**：`event` + `queue`（去重、可关闭）
- [ ] **Stage 3 · 消费与分发**：`worker` + `controller.Manager`
- [ ] **Stage 4 · 调谐**：Pod / ReplicaSet / Deployment 三个 Reconcile
- [ ] **Stage 5 · 真实生态**：client-go / informer / controller-runtime

## 运行

```bash
go run .
```

Stage 0 的预期输出：

```
KIND         NAME                 NAMESPACE    INFO
Pod          nginx                default      Running
Pod          mysql                default      Running
Deployment   ruoyi                ruoyi        desired=3
Deployment   ruoyi                prod         desired=1
ReplicaSet   nginx-replicaset     default      desired=3 current=0
```

## 目录

```
main.go               装配 + 解析 + 打印（每个 Stage 往上加）
resource/             资源模型（Pod / Deployment / ReplicaSet）
k8sinterface/         公共接口（Resource）
factory/              kind → 构造函数 的注册表
parser/               YAML 多文档 → []Resource
namegenerator/        Pod 随机后缀（Stage 4 用）
test.yaml             测试清单
```

**Stage 0 刻意没有的东西**（都需要你自己写）：

`store/`、`event/`、`queue/`、`worker/`、`controller/`

## 每个 Stage 的验收标准

### Stage 1 · 存储层

```go
type Store interface {
    Create(r k8sinterface.Resource) error
    Get(kind, namespace, name string) (k8sinterface.Resource, error)
    Update(r k8sinterface.Resource) error
    Delete(kind, namespace, name string) error
    List(kind, namespace string) ([]k8sinterface.Resource, error)
}
```

- [ ] 创建 → 读回 → 修改 → 删除，五步全部正确
- [ ] 同名同 namespace 重复创建返回错误
- [ ] 读不到时返回明确的 error，而不是 nil, nil
- [ ] 获取到的对象是**副本**，改它不会影响存储（DeepCopy 的起点）

> 提示：内部用 `map[string]k8sinterface.Resource`，key 用 `namespace/name`；
> 如果要按 kind 分，可以 `map[string]map[string]Resource`。
> 不要直接用 `[]Pod`，那样 `append` 扩容会让之前返回的指针失效。

### Stage 2 · 事件与队列

```go
type Queue interface {
    Add(key string)
    Get() (key string, shutdown bool)
    ShutDown()
}
```

- [ ] 同一个 key 连续 Add 100 次，只被 Get 到 1 次（去重）
- [ ] `ShutDown()` 之后 `Add` 不 panic，`Get` 立刻返回 shutdown=true
- [ ] 队列空时 `Get` 阻塞，`ShutDown` 能唤醒它
- [ ] 重复 `ShutDown` 不 panic

> 提示：`chan` 做不到"关闭后还能写"，换成 `sync.Mutex` + `sync.Cond` + `map` 去重集合。

### Stage 3 · 消费与分发

- [ ] 启动 N 个 worker，从队列取 key
- [ ] `Manager` 按 key 找到对象，再按 `GetKind()` 找到对应控制器
- [ ] 优雅退出：`ShutDown` → worker 把剩余任务处理完 → `wg.Wait()` 返回
- [ ] 主 goroutine 不再提前退出

### Stage 4 · 调谐

- [ ] PodController：状态不同才写回，相同则不写（避免事件自激）
- [ ] ReplicaSetController：按 `Spec.Replicas` 与实际的 Pod 数差异增删
- [ ] DeploymentController：由 Deployment 生成 ReplicaSet
- [ ] 删除资源后 reconcile 返回 nil，而不是 panic
- [ ] 所有写操作都是幂等的

### Stage 5 · 接真实 k8s

| 你的实现 | client-go 对应 |
|---|---|
| `factory.Registry` | `scheme.AddKnownTypes` / `scheme.New` |
| `parser.Parser` | `UniversalDeserializer` |
| `store` | kube-apiserver + etcd |
| `event` + `queue` | informer + `workqueue.RateLimitingInterface` |
| `worker` + `Manager` | `Controller.processNextWorkItem` |
| `Reconcile` | `Reconciler.Reconcile(ctx, req)` |

## 约定（从上一个项目学到的）

1. 库代码不 `panic`，一律返回 `error`；只有 `main` 可以决定退出。
2. 错误要能追溯，用 `fmt.Errorf("...: %w", err)`，不要吞掉。
3. 结构体方法用指针接收者，接口存放指针。
4. 不返回内部 slice 元素的指针；要返回副本。
5. 命名用 Go 风格：`namespace` 不是 `nameSpace`，`handler` 不是 `handel`。
6. 写之前先比较：**状态没变就不写**，否则事件会自激。
7. 每加一个 Stage，先写验收测试，再写实现。
