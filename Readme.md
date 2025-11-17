

Solana报告

以下报告基于 2025 年最新公开资料整理，涵盖 Solana 交易生命周期、BPF 加载器原理及账户模型与 EVM 的横向对比，可直接用于技术评审或白皮书附录。

-------------------------------------------------
一、Solana 交易生命周期流程图
-------------------------------------------------
（注：Solana 无公开官方流程图，以下为社区与验证者文档提炼出的“文字可转图”流程，可直接用 Mermaid/PlantUML 渲染）

```mermaid
%% -------------------------------------------------
%% Solana Transaction Lifecycle – 2025 Mainnet
%% -------------------------------------------------
flowchart TD
    Client([客户端组装交易\n签名完成]) -->|1232 B 报文| RPC[RPC / 网关节点]
    RPC -->|转发| SigVerify{SigVerify 模块\n检查签名 & recentBlockhash}
    SigVerify -->|非法| Drop1(((丢弃)))
    SigVerify -->|合法| GulfStream[Gulf Stream\n缓存并转发给\n当前 + 下 2 Leader]
    
    GulfStream -->|到达| TPU[Leader TPU\n（Transaction Processing Unit）]
    TPU --> Banking[Banking Stage\n反序列化 & 收费检查]
    Banking -->|失败| Drop2(((丢弃)))
    Banking -->|成功| Sealevel[Sealevel 并行调度\n预声明读写集\n按冲突检测分组]
    
    Sealevel -->|无冲突| BPF[BPF 执行引擎\n调用链上程序]
    BPF -->|成功| POH[PoH 顺序哈希\n生成 Entry]
    BPF -->|失败| Drop3(((丢弃)))
    
    POH -->|Entry| Turbine[Turbine 纠删码\n拆分为 Shreds]
    Turbine -->|广播| Validators[验证者 TVU\n（Transaction Validation Unit）]
    
    Validators --> Replay[Replay Stage\n重放 & 状态写]
    Replay --> Vote[Tower BFT 投票]
    Vote -->|< 66% Stake| Retry{再投票}
    Vote -->|≥ 66% Stake| Commit[区块确认 & 最终性]
    Commit --> Ledger[账本持久化\n状态写入磁盘]
    
    style Client fill:#fff5f5,stroke:#ff6b6b
    style Commit fill:#e8f5e9,stroke:#4caf50
    style Drop1 fill:#ffcdd2,stroke:#f44336
    style Drop2 fill:#ffcdd2,stroke:#f44336
    style Drop3 fill:#ffcdd2,stroke:#f44336
```


关键参数
• 交易上限：1232 B（MTU）
• 有效期：≈ 150 slot（~1 min）
• 确认时延：2–5 s（2025 年主网实测）

资料来源：

-------------------------------------------------
二、BPF 加载器工作原理图（文字版）
-------------------------------------------------
Solana 使用自制 BPF 加载器（solana_bpf_loader_program.so）完成链上代码部署与执行，核心流程如下：

```mermaid
graph LR
subgraph 部署阶段
A[开发者 cli] -->|ELF.so| B[Loader 检查 ELF 头<br>验证版本、段表、符号表]
B --> C[计算租金<br>按字节计费]
C --> D[创建 ProgramData 账户<br>存字节码]
D --> E[创建 Program 账户<br>仅存元数据（只读）]
end
subgraph 运行阶段
F[交易调用] --> G[Sealevel 调度]
G --> H[Loader 验证输入<br>账户签名/权限]
H --> I[JIT 编译<br>rbpf vm]
I --> J[执行指令<br>修改数据账户]
J --> K[退出时回写<br>仅允许数据账户写]
end
```


安全机制
• 字节码必须来自官方编译器（rustc + solana-bpf-sdk）
• 运行时禁止动态加载、禁止 syscall 白名单外调用
• 每次执行前重新校验 ELF hash，防止 ProgramData 被替换

资料来源：

-------------------------------------------------
三、账户存储模型对比（Solana vs EVM）
-------------------------------------------------
维度 | Solana | EVM
---|---|---
账户类型 | • 程序账户（只读代码）<br>• 数据账户（状态，由程序所有）<br>• 原生账户（系统、投票等） | • 外部账户（EOA，私钥控制）<br>• 合约账户（代码+存储，地址计算）
存储成本 | 租金制：按字节预存 ≥2 年 SOL，关闭可退 | 一次性 Gas，永久存储
并行执行 | 可并行：交易需预声明读写集 | 顺序执行：无共享状态声明
跨合约调用 | CPI（Cross-Program Invocation），可直接写对方数据账户 | 合约间消息调用，只能写自己的 storage
代币实现 | SPL：Mint + Token Account 一对多模型，每用户每代币独立账户 | ERC-20：单合约内 mapping(address=>uint256)，用户无独立账户
存储示例 | 用户持 5 种代币 → 5 个 Token Account | 用户持 5 种代币 → 5 个 mapping 记录，仍 1 个合约地址
开发语言 | Rust（Anchor 框架） | Solidity

-------------------------------------------------
四、结论与选型建议
-------------------------------------------------
• 高频低延迟场景（订单簿、游戏）优先 Solana：并行 + 2 秒级确认，但需管理租金与账户权限。  
• 复杂业务逻辑、强组合性 DeFi 协议可继续基于 EVM：生态成熟，开发门槛低，但受顺序执行与 Gas 波动限制。  
• 跨链方案：可在 EVM 端做状态验证，Solana 端做高速结算，利用去中心化预言机或 zk 轻客户端完成双向锚定。
