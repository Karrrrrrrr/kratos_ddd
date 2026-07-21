# kratos_ddd

这是一个用 Go、Kratos 分层习惯和 Wire 依赖注入搭起来的 DDD 实验仓库。

仓库目前不追求完整业务闭环，而是用“开卡”这个很小的场景，表达一种业务组织方式：业务能力应该按领域拆开，服务层只负责接入和编排入口，领域层通过显式接口声明自己需要的能力，避免 `biz` usecase 之间互相构造注入，最终由 Wire 在启动时完成装配。

## 想表达的意图

这个仓库主要在验证几个设计点：

1. **Service 不承载核心业务**

   `service.CardService` 只是应用入口适配层。它接收外部请求，把 DTO 转成 `biz` 层请求，然后调用 `CardUsecase`。

2. **Usecase 保持领域语义**

   `biz.CardUsecase.OpenCard` 表达“开卡”这个业务动作。开卡过程中需要计算费用、创建交易、查询交易统计，但这些能力不是直接硬编码成全局依赖，而是通过接口声明出来。

3. **解决 biz 互相注入的问题**

   在常见写法里，如果 `CardUsecase` 需要计算费用，就会在结构体里注入 `FeeUsecase`；如果 `FeeUsecase` 又需要分析交易退款率，就继续注入 `TransactionUsecase` 或 `TransactionAnalyzerUsecase`。

   业务复杂后很容易变成这样：

   ```go
   type CardUsecase struct {
       feeUsecase *FeeUsecase
       txUsecase  *TransactionUsecase
   }

   type FeeUsecase struct {
       txUsecase *TransactionUsecase
   }

   type TransactionUsecase struct {
       cardUsecase *CardUsecase
   }
   ```

   这种结构的问题是：usecase 的构造依赖越来越重，调用某个方法需要的能力和整个对象持有的依赖混在一起，最后容易出现循环依赖，也会让 Wire 装配变得脆弱。

   这个仓库的处理方式是：**usecase 自身不持有其他 usecase，跨业务能力通过方法参数传入**。

   例如 `CardUsecase` 本身没有注入 `FeeUsecase` 和 `TransactionUsecase`：

   ```go
   type CardUsecase struct {
       // cardRepo ...
   }
   ```

   它在执行 `OpenCard` 时，只声明这次流程需要哪些能力：

   ```go
   func (c *CardUsecase) OpenCard(ctx context.Context, provider interface {
       FeeCalculatorProvider
       TransactionCreatorProvider
       TransactionAnalyzerProvider
   }, req *OpenCardRequest) error
   ```

   也就是说，依赖不再是“构造 `CardUsecase` 时必须注入一堆其他 usecase”，而是“执行这个业务动作时，需要一个能提供这些能力的对象”。

4. **用 Provider 组合能力**

   每个业务能力都通过小接口暴露，例如：

   - `FeeCalculatorProvider`
   - `TransactionCreatorProvider`
   - `TransactionAnalyzerProvider`

   Usecase 方法只声明自己需要的 Provider 组合。这样依赖关系在函数签名里是显式的，也方便以后把某个能力拆成更细的实现。

   当前这个“能力容器”由 `service.CardService` 承担：

   ```go
   type CardService struct {
       cardUsecase *biz.CardUsecase

       biz.TransactionCreatorProvider
       biz.TransactionAnalyzerProvider
       biz.FeeCalculatorProvider
   }
   ```

   所以 `service.CardService` 既是入口适配层，也是一次业务流程所需能力的组合者。`biz` 层的 usecase 不互相保存对方，只从传入的 provider 上拿到当前方法需要的能力。

5. **为什么叫 Provider**

   这里叫 `Provider`，核心含义是“能力提供者”。

   `CardUsecase` 不想知道费用计算能力来自哪个具体对象，只需要能拿到一个 `FeeCalculator`：

   ```go
   type FeeCalculatorProvider interface {
       GetFeeCalculator() FeeCalculator
   }
   ```

   所以 `Provider` 的职责不是承载业务规则，而是把某个业务能力提供出来。它回答的问题是：

   ```text
   当前业务流程需要 FeeCalculator，谁能提供？
   当前业务流程需要 TransactionAnalyzer，谁能提供？
   当前业务流程需要 TransactionCreator，谁能提供？
   ```

   从这个角度看，它也可以叫 `Proxy`，尤其是类比 Java 里的写法时：

   - `Proxy` 更强调“代理调用”：调用方通过代理对象访问背后的真实对象，代理层可以附加缓存、事务、权限、远程调用等行为。
   - `Provider` 更强调“提供能力”：调用方从它这里取到某个能力接口，然后继续按领域语义调用。

   当前仓库里的对象更接近 `Provider`，因为它主要做能力暴露和组合，不重点表达代理增强逻辑。如果未来在这里加缓存、事务、RPC 转发、权限控制，它也可以演进成类似 Java 里的 `Proxy` 或 `Facade`。

6. **为什么 Provider 返回 interface，而不是具体 usecase**

   Provider 返回的是能力接口，而不是具体 usecase：

   ```go
   type FeeCalculatorProvider interface {
       GetFeeCalculator() FeeCalculator
   }
   ```

   这里没有写成：

   ```go
   type FeeCalculatorProvider interface {
       GetFeeUsecase() *FeeUsecase
   }
   ```

   这是有意的。

   项目初期，业务通常还比较小，一个 `Usecase` 里可能顺手放了多个能力。例如当前的 `TransactionUsecase` 同时有：

   - `CreateTransaction`
   - `CalculateRefundRate`

   但随着业务增长，`TransactionUsecase` 可能会越来越大。后面如果发现“交易分析”已经是一块独立能力，就可以把它拆出去：

   ```go
   type TransactionAnalyzerUsecase struct {
       // analyzerRepo ...
   }

   func (c *TransactionAnalyzerUsecase) CalculateRefundRate(ctx context.Context, accountID int64) (int64, error) {
       return 0, nil
   }
   ```

   因为调用方依赖的是 `TransactionAnalyzer` 接口：

   ```go
   type TransactionAnalyzer interface {
       CalculateRefundRate(ctx context.Context, accountID int64) (int64, error)
   }
   ```

   所以后续拆分时，主要只需要调整 Provider 的实现和 Wire 装配：

   ```go
   func NewTransactionAnalyzerProvider(uc *TransactionAnalyzerUsecase) TransactionAnalyzerProvider {
       return &transactionAnalyzerProvider{analyzer: uc}
   }
   ```

   `CardUsecase.OpenCard` 和 `FeeUsecase.CalculateFeeCard` 这类调用方不需要关心退款率到底来自 `TransactionUsecase`，还是来自新拆出来的 `TransactionAnalyzerUsecase`。它们的函数签名仍然只依赖：

   ```go
   provider interface {
       TransactionAnalyzerProvider
   }
   ```

   这就是 Provider 返回 interface 的核心价值：**让调用方绑定在稳定的业务能力上，而不是绑定在当前阶段的代码组织方式上**。

   如果 Provider 直接返回具体 usecase，调用方会自然写出：

   ```go
   provider.GetTransactionUsecase().CalculateRefundRate(ctx, accountID)
   ```

   这类写法一旦以后把 `CalculateRefundRate` 从 `TransactionUsecase` 拆出去，调用方就必须跟着改。返回 interface 后，拆分变成 Provider 和构造层的事情，而不是所有调用方的事情。当前代码里的创建交易能力已经按这个方向拆成了 `TransactionCreatorProvider`：

   ```go
   type TransactionCreatorProvider interface {
       GetTransactionCreator() TransactionCreator
   }

   type TransactionCreator interface {
       CreateTransaction(ctx context.Context, req *CreateTransactionRequest) error
   }
   ```

7. **接口先于拆分**

   例如 `TransactionUsecase` 当前同时提供创建交易和计算退款率。`CalculateRefundRate` 已经通过 `TransactionAnalyzer` 接口暴露，后续如果要把交易分析拆成独立 usecase 或独立服务，调用方不需要大改。

8. **Wire 负责组装，不把装配逻辑散落到业务代码**

   `wire.go` 声明依赖集合，`wire_gen.go` 生成实际构造逻辑。业务代码只关心自己需要什么能力，不关心这些能力如何被创建。

## 当前业务流程

入口在 `main.go`：

```go
app, cleanup := initApp()
defer cleanup()

err := app.cardService.OpenCard(context.Background(), &service.OpenCardRequest{
    Amount: 1,
})
```

调用链大致是：

```text
main
  -> service.CardService.OpenCard
    -> biz.CardUsecase.OpenCard
      -> FeeCalculator.CalculateFeeCardWithCache
        -> TransactionAnalyzer.CalculateRefundRate
      -> TransactionUsecase.CreateTransaction
```

也就是说，开卡流程当前包含：

1. 计算开卡手续费。
2. 手续费计算过程中借用交易分析能力，例如计算退款率。
3. 创建一笔交易，记录金额和手续费。

## 互相注入是如何被拆开的

以当前开卡流程为例：

```text
CardUsecase.OpenCard
  需要：计算费用、创建交易、分析交易退款率
```

如果直接注入，`CardUsecase` 可能要持有 `FeeUsecase` 和 `TransactionUsecase`；而 `FeeUsecase` 计算费用时又需要分析交易退款率，可能继续持有 `TransactionUsecase`。这会让 `biz` 层对象之间形成网状依赖。

当前仓库把这个问题拆成三层：

1. **能力接口**

   `FeeCalculator`、`TransactionAnalyzer` 这类接口描述“能做什么”，而不是描述“依赖哪个 usecase”。

2. **Provider 接口**

   `FeeCalculatorProvider`、`TransactionAnalyzerProvider` 这类接口描述“从哪里拿到能力”。

3. **组合者**

   `service.CardService` 组合多个 Provider，并在调用 `CardUsecase.OpenCard` 时把自己作为 provider 传入。

最终效果是：

```text
不是：
CardUsecase -> FeeUsecase -> TransactionUsecase -> ...

而是：
CardUsecase.OpenCard(provider)
  -> provider.GetFeeCalculator()
  -> provider.GetTransactionCreator()
```

`CardUsecase` 不关心 `FeeCalculator` 背后是不是 `FeeUsecase`，`FeeUsecase` 也不需要在构造时持有 `TransactionUsecase`。它们只在具体业务方法执行时，通过小接口拿到本次需要的能力。

这样做的收益是：

- 降低 `biz` usecase 构造时的互相依赖。
- 避免 Wire 在 usecase 层遇到循环注入。
- 每个方法的协作需求直接体现在函数签名里。
- 后续拆分细粒度 usecase 或替换实现时，调用方主要依赖接口，不依赖具体结构体。
- 单测时可以按方法需要构造一个假的 provider，而不是初始化整套业务对象图。

## 和 DDD 的关系

这个模式不是 DDD 本身，它解决的是 DDD 落地时经常出现的一个工程问题：**多个 usecase 需要协作，但又不希望领域层对象互相注入成一张网**。

DDD 更关注的是领域模型、聚合边界、业务语言、领域规则和应用层编排。这个仓库里的 Provider 写法对 DDD 的帮助主要体现在：

1. **让领域能力更显式**

   `FeeCalculator`、`TransactionAnalyzer` 这些接口按业务能力命名，而不是按技术实现命名。调用方看到的是“计算费用”“交易分析”，不是“某个结构体依赖某个结构体”。

2. **让 usecase 的协作边界更清楚**

   一个 usecase 方法需要什么能力，就在方法签名里声明什么能力。这样比在结构体字段里长期挂一堆依赖更清楚，因为字段级依赖无法说明哪个方法真的用到了它。

3. **减少领域层的双向依赖**

   DDD 里最怕的是领域服务、应用服务、仓储、外部服务混在一起互相调用。Provider 把“能力获取”集中到组合者上，让 `biz` 里的 usecase 尽量只表达业务动作。

4. **方便按领域能力继续拆分**

   当前 `TransactionUsecase` 同时实现了 `CreateTransaction` 和 `CalculateRefundRate`。因为退款率已经通过 `TransactionAnalyzer` 接口暴露，未来可以自然拆成 `TransactionAnalyzerUsecase`，甚至独立服务，而不需要让开卡流程感知具体拆分。

5. **更容易测试业务规则**

   测试 `CardUsecase.OpenCard` 时，只需要提供一个满足 `FeeCalculatorProvider`、`TransactionCreatorProvider`、`TransactionAnalyzerProvider` 的 fake provider。测试关注点可以放在开卡流程本身，而不是整套依赖注入图。

它不能自动让系统“变成 DDD”。如果聚合边界、领域语言、业务规则还是混乱的，Provider 只能降低依赖混乱，不能替你完成领域建模。它更像是一个让 DDD 分层更容易维持的工程手段。

## 目录结构

```text
.
├── biz/                 # 领域业务层，放 usecase、能力接口和 provider
│   ├── card.go          # 开卡业务流程
│   ├── fee.go           # 手续费计算
│   ├── fee_calculator.go
│   ├── transaction_analyzer.go
│   └── tx.go            # 交易创建与交易相关能力
├── service/             # 应用服务层，负责接入请求并调用 biz
├── wire.go              # Wire 注入声明
├── wire_gen.go          # Wire 生成代码
└── main.go              # 示例入口
```

## 运行

仓库的 `go.mod` 声明使用 Go 1.26：

```text
go 1.26
```

确认本机 Go 版本满足要求后运行：

```bash
go run .
```

重新生成 Wire 代码：

```bash
go generate ./...
```

或直接执行：

```bash
go run -mod=mod github.com/google/wire/cmd/wire
```

## 设计取舍

这个仓库故意没有引入数据库、HTTP/gRPC transport、repository 实现和完整 Kratos 工程模板。当前重点是让领域层依赖关系尽可能清楚：

- 业务入口由 service 暴露。
- 业务规则放在 biz usecase。
- 跨 usecase 能力通过小接口声明，不在 usecase 结构体里互相注入。
- Provider 作为方法级能力集合传递。
- Wire 在外层完成对象构造。

这种写法适合用来探索复杂业务系统里的 usecase 协作方式，尤其是当一个业务动作需要多个领域能力参与，但又不希望领域对象之间形成隐式、僵硬的互相依赖时。
