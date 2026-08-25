# cp-atten

cp-atten 是埋地管道阴极保护电流衰减核算命令行工具。用户以 JSON 给出管道纵向电阻 r、涂层漏电电导 g、注入点电流 I0、管长 L 与保护电位准则（相对铜/硫酸铜参比电极 CSE），工具把管道建模为电阻–电导传输线，解二阶方程 d²E/dx² = r·g·E，输出电位/电流沿管长的分布、衰减常数 α=√(r·g)、特征阻抗 Zc=√(r/g) 与保护长度。远端边界支持两种钉死工况：绝缘（有限长，远端电流为 0，电位按 cosh 双曲衰减）与无穷长（电位按 e^{-αx} 指数衰减）。它只做分布内核核算，不做防腐施工派工、涂层采购，也不做均匀失重速率计算。

## 用法

```text
go run . profile example/coated-km.json
```

`profile` 打印完整核算报表：传输线参数、派生量（α、Zc、αL）、电位/电流分布表（x、电位偏移 ΔE、沿管电流 I、管地电位 E）、保护长度与是否过保护。其它子命令：

```text
cp-atten summary <算例.json>     精简摘要（供脚本解析）
cp-atten table <算例.json>       只打印电位/电流分布表
cp-atten check <算例.json>       交叉规则自查（g×10 / I×2 / r×2 / g=0 / 有限长非指数）
cp-atten compare <a.json> <b.json>  对照两段管道的保护长度
cp-atten version / help
```

算例文件路径写 `-` 时从 stdin 读取：

```text
cat example/coated-km.json | cp-atten profile -
```

### 算例格式

`example/coated-km.json` 是预置的好涂层算例（涂层漏电小，α=1e-3 /m），`example/bare-5km.json` 是其裸管对照（漏电大 10 倍），`example/infinite-10km.json` 演示无穷长边界。均可直接运行：

```json
{
  "name": "coated 5km pipeline, single injection",
  "resistance": 5.0e-4,
  "conductance": 2.0e-3,
  "current": 1.0,
  "length": 5000,
  "boundary": "insulated",
  "natural_potential": -0.55,
  "criterion": -0.85,
  "overprotection": -1.20,
  "samples": 11
}
```

- 必填：`resistance`（Ω/m）、`conductance`（S/m）、`current`（A）、`length`（m）。
- 可选：`name`、`boundary`（`insulated`|`infinite`，默认 `insulated`）、`natural_potential`（默认 −0.55 V CSE）、`criterion`（保护准则，默认 −0.85 V CSE）、`overprotection`（过保护阈值，默认 −1.20 V CSE）、`samples`（分布表采样点数，默认 21）、`notes`。

## 关键约定

- 衰减常数钉死为 α=√(r·g)，特征阻抗钉死为 Zc=√(r/g)，两者同时成立。
- 有限长绝缘边界必须用双曲解：远端电流 I(L)=0，电位按 cosh(α(L−x)) 衰减；不用指数 e^{−αx} 套有限长开路（指数近似的远端电位会被低估）。
- 坐标约定：x=0 为注入点，x=L 为远端；电位偏移 ΔE(x) 相对自然电位单调递减，管地电位 E(x)=natural−ΔE(x)。
- 保护长度是满足 E(x) ≤ −0.85 V（criterion）的最远距离；注入点电位低于 overprotection（−1.20 V）时标记过保护风险。
- 交叉规则：涂层变差（g×10）→ α 升高、保护长度缩短；注入电流加倍 → 全程电位偏移加倍；管道电阻加倍 → α 升高；g=0 理想绝缘 → 电流不入地，按线性特判（I(x)=I0 恒定，ΔE(x)=r·I0·(L−x)），不除零。
- `check` 子命令可随时核对上述规则是否全部成立。

## 失败行为

电阻 r≤0、电导 g<0、电流 I0≤0、管长 L≤0、边界未知、准则档位次序非法（如保护准则不比自然电位更负）、采样点数越界、JSON 语法错误、文件不存在，一律向 stderr 输出错误信息并以非零退出码结束，绝不静默给出数值。

## 构建与测试

```text
go build ./...
go test ./...
go run . profile example/coated-km.json
```

## 目录

- `internal/line/` — 传输线模型：参数校验、α/Zc、双曲/指数/理想绝缘三套解、分布采样
- `internal/rule/` — 保护准则：保护长度、过保护判定、交叉规则自查
- `internal/io/` — 算例文档加载（文件/stdin）、默认值、校验与报表渲染
- `example/` — 离线小算例
