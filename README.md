# gosa — go → sla → sa frontend

Go 前端新线（2026-11-25 定）：`.go` → `.sla` →（sla 编译器）→ SA → 原生二进制。

旧线 `go2sa`（.go 直发 .sa）已封存于分支 `legacy/go2sa-direct-sa`，不再维护；
本仓 main 为新线。旧线的 demos 语料（main.go + expected.stdout + expect.refused）
全部保留为新线的差分验收规格；旧线生成的 main.sa 已随封存移出 main（分支上仍在）。

管线：
```
.go --[go/parser + go/types]--> 分析 --[emit SLA text]--> .sla
    --[sla build-exe]--> SA --> 原生二进制
```

前端只做 AST→AST 翻译与 Go 语义映射；类型检查、所有权推断、chan/select、
动态值（any）等语义面复用 SLA 编译器与其运行时，不在前端重造。

### 验收

- `bash demos/run.sh` 检查入仓译文快照和 `expect.refused` 拒绝指纹。
- `go test ./cmd/... ./internal/...` 运行 Go 真值与前端译文回归；不把故意
  非法的 `demos/` 样例当 Go 包编译。
- 安装同一套 `sla`、`sa`、标准库和链接工具后，运行
  `GOSLA_NATIVE=1 go test ./cmd/... ./internal/...`。同一 Go 源先用 Go
  运行取真值，再用 gosla 发射、SLA 生成 SA、SA 编译运行；逐字节比 stdout。
  不设该开关会明确跳过目标执行，不计为端到端通过。

混合显式下标和顺序元素的数组字面量遵循 Go 的索引规则。下标乱序且值不是
常量时，直接绑定的 `int`/`bool` 数组先按源码顺序求值；嵌入到更大表达式而
不能安全提升求值顺序的形状会定位拒绝。空标识符赋值保留已支持的右端求值，
不会替丢弃结果的 `append` 擅自修改原变量。

普通 `for` 的 `continue` 回到本层的 post，再次判定循环条件；内层循环不会
误推进外层 `range`。支持的 `go f(...)` 中，需要计算的 `int`/`bool` 参数
在调用方按源码顺序求值后再启动线程。计算结果为其他类型的参数需先显式绑定；
现有 goroutine 生命周期及块末 join 限制不变。

`select` 的 `default` 支持不含通信臂和只含一个通信臂两种形态；后者目前限
命名的 `chan int`/`chan bool`，send 的值即使最终选 default 也先求值。
带 default 的多通信臂仍明确拒绝：当前原生后端按声明顺序选可立即通信的臂，
不能替代 Go 的均匀伪随机选择。不带 default 的多通信臂保留既有发射；
仅一臂就绪时可对照 Go 验证，多个同时就绪时只检查选中合法的就绪臂，不比较
逐字节输出或选择分布。

通信臂或 default 中直接写在臂体里的 `break`，以及简单的
`if 条件 { break }`，只退出当前 select，不会跳出外层循环。条件只在选中该臂后
求值一次。带标签或更复杂的 select 退出形态仍明确拒绝。

普通表达式 `switch` 按源码顺序检查有标签的 `case`，命中后不再求值其余
`case`。即使 `default` 写在最前或中间，也只有在所有 `case` 都未命中时才
进入。不带表达式的 `switch { ... }` 按隐式 `true` 处理，不查找同名 Go
标识符，单个条件内部仍保持短路。带初始化语句的 `switch`、可达的
`fallthrough` 及省略表达式时直接在 `case` 内求值的非恒定数组 `len` 仍明确拒绝。

直接发射为 SLA `switch` 的分支中，直接的 `break` 和简单的
`if 条件 { break }` 只退出当前 switch，不会跳出外层循环。条件求值一次，
也不改变 `continue` 或 `return` 的目标。复杂或带标签的 `break`，以及
`Str` 路径中以 switch 为目标的 `break`，仍明确拒绝。

SLA 降低通信臂后的槽位清理使用 `MEM_FORGET_U64`。普通作用域块（包括
`for`/`range` 生成的外层块）中的非阻塞通信 `select` 显式导入已有的
`sa_std/mem.sa`，弥补当前 Zig SLA 的宏依赖扫描不遍历该块；仅有 default
的语句仍不调用运行时。不改变选臂策略。

这里的验证限于原生端。另一个 goroutine 参数用例
（`TestGoArgumentEvaluationOracle`）在原生与 Go 一致，但 SA
`20e6e650` 的 JS、C 产物在运行时仍报 `unsupported memset`；
该问题与这个宏导入无关。Wasm 未验证。

切片 `range` 固定入口长度。未换底层存储时继续读取原切片的当前元素；独立、
无潜在元素写入的整数/布尔切片重绑定保留旧值。需要同时跟踪扩容或重绑与可能的
别名写入时会明确拒绝，尚不假装具备 Go 的共享切片头。可证明新建的计算切片只求值
一次；数组只取下标时遵守常量长度的求值例外，取值且写原数组时保留标量数组快照。

直接绑定 `n := len(arrayExpr)`（也含赋值和变量初始化）时，若 `int`/`bool`
数组的长度在 Go 中不是常量，先求值并保存数组一次，再取长度。常量长度仍不
求值数组操作数；本次不改嵌套表达式或指针数组的处理。
普通 `switch len(arrayExpr)` 的整个标签也按此规则在检查第一个 `case` 前
求值，不会提前求值各 `case` 的表达式。

`make([]T, n)` 先求值长度再创建并绑定切片，零值填充不重复计算长度，也不会把
`xs = make([]int, len(xs))` 的长度读成新切片的长度。直接 `range make` 在
已有常量长度之外，支持用命名或可证明新建的切片的内建 `len` 作为 `[]int`
或 `[]bool` 的长度。其他动态长度（包括必须保留操作数副作用的数组 `len`）
仍不直接纳入。

通道 `range` 目前支持命名、可接收的 `chan int`/`chan bool`（含只接收类型）。
入口记住通道，在每次迭代前接收；依据关闭标志结束，缓冲中的 `0` 和 `false`
仍是正常消息。支持单变量的 `:=`、`=`、省略变量、`continue` 和
`break`。也支持 `range source(ch)`：直接调用的参数限 `int`、`bool` 和命名
的标量通道，返回值必须是调用方传入、未重绑的通道参数。允许一层
`return source(ch)` 转发，内层调用必须只接收该通道且原样返回。入口只求值
一次，不转移清理责任。更深的转发、其他计算通道、从函数返回新建且仍存活
的通道、循环体重绑通道和其他载荷类型仍明确拒绝。
