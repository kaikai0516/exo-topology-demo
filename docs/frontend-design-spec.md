# Exo Topology Frontend Design Spec

这份规范用于指导其他 AI 生成与本项目一致风格的前端页面。目标不是“做一个普通监控面板”，而是做一个带有 `exo` 气质的拓扑可视化页面：冷静、克制、科技感强、拓扑优先、信息密度高但不拥挤。

## 1. 设计目标

- 页面第一眼应该让用户看到“中心节点 + 多台计算节点”的关系，而不是表格或卡片墙。
- 视觉关键词：`dark grid`, `terminal sci-fi`, `neon yellow center`, `neon green live nodes`, `radial topology`, `minimal but sharp`.
- 页面必须偏“控制台”而不是“营销页”，不能出现大面积圆角、渐变按钮堆叠、玻璃拟态、卡片瀑布流。
- 重点是“拓扑结构”和“节点状态”，不是企业 BI 大盘。

## 2. 信息层级

页面的信息层级必须固定：

1. 第一层：中心节点和所有计算节点的连接关系
2. 第二层：节点在线/离线状态
3. 第三层：每个节点的核心摘要信息
4. 第四层：点击节点后查看详细配置

默认态下不要把所有详细信息铺满屏幕。默认只显示“够判断拓扑状态”的摘要，深入信息放进抽屉或详情面板。

## 3. 页面结构

推荐固定为三部分：

- 顶部 Header
  - 左侧是品牌或页面名，例如 `exo TOPOLOGY`
  - 右侧是连接状态、在线节点计数、`ADD NODE` 按钮
- 左侧 Summary Rail
  - 展示中心服务器摘要
  - 展示在线节点数、CPU 总核数、总内存、GPU 数量、GPU 显存等汇总指标
- 主区域 Topology Canvas
  - 黑色网格背景
  - 中心节点置中
  - 计算节点环形/径向分布
  - 节点详情通过抽屉弹出，不遮挡整个页面

移动端可以把左侧 rail 折叠为顶部横向滚动摘要，但拓扑区域仍然要占主视区。

## 4. 拓扑布局规则

- 中心节点必须位于画布视觉中心。
- 计算节点围绕中心呈径向分布，节点数较少时优先等角度分布。
- 连接线必须从中心出发，直接连到每个计算节点。
- 拓扑图默认不做复杂力导向漂移动画，避免页面抖动。
- 节点位置应稳定；SSE 刷新时不要频繁重排。

如果节点数量较少，环形布局优先于列表。这个项目的“拓扑味道”核心就来自中心辐射关系。

## 5. 视觉语言

### 5.1 颜色

- 背景：近黑色，不是纯黑，推荐 `#090a0b` 到 `#111315`
- 网格线：低对比灰绿或灰蓝，透明度低
- 中心节点：荧光黄 / 金黄
- 在线节点：荧光绿
- 离线节点：灰色或灰白，不要红色主导
- 辅助文案：中低对比灰

不要使用紫色主题、蓝紫渐变、白底深字等通用 AI 审美。

### 5.2 字体

- 首选等宽或控制台感字体，用于绝大多数 UI
- 品牌字可以用更有张力的无衬线，但不要花哨
- 节点名、状态、指标要有明显字重与字号区分

推荐风格：

- 主字体：`JetBrains Mono`, `Cascadia Code`, `SFMono-Regular`, `Consolas`
- 品牌标题：可用更硬朗的 sans-serif

### 5.3 形状

- 节点以圆形为主
- 中心节点必须比普通节点大一档以上
- 节点边框、轨道线、脉冲环都应偏细
- 不要做厚重卡片感

## 6. 动效规范

只允许少量“有意义”的动效：

- 在线链路用轻微虚线流动
- 在线节点有轻微脉冲
- 中心节点有缓慢轨道旋转或发光
- 抽屉/弹窗使用短距离平移进入

禁止：

- 大幅弹跳
- 连续缩放抖动
- 力导向图频繁漂移
- 无意义粒子背景

如果用户启用 `prefers-reduced-motion`，需要基本关闭动画。

## 7. 节点摘要展示规则

每个计算节点默认只显示：

- 节点名
- CPU 核数，例如 `32C`
- GPU 数量，例如 `1 GPU`
- 在线状态点

中心节点默认显示：

- 主机名
- 地址
- CPU 核数与 GPU 数量摘要

摘要必须短，不能在拓扑图上直接堆 OS、内存、磁盘、温度等长信息。

## 8. 详情抽屉规则

点击节点后打开右侧或底部详情抽屉，展示：

- 网络与系统信息
  - IP
  - OS
  - Kernel
  - Architecture
- 计算信息
  - CPU 型号
  - 逻辑核数
  - CPU 使用率
  - 内存用量 / 总量
  - 磁盘用量 / 总量
- GPU 列表
  - 厂商
  - 型号
  - 显存
  - 利用率
  - 温度
- 最后心跳时间
- Agent 版本

详情区要继续保持控制台风格，不要切换成另一套卡片设计语言。

## 9. 交互约束

- 页面首次加载先拉 `/api/topology`，再连 `/api/events`
- SSE 断开时要自动重连
- 在重连成功前，不要接收陈旧事件
- 节点离线时样式要明显变灰，但仍保留在拓扑里
- SPA 子路由和刷新必须回到 `index.html`

## 10. 绝对不要出现的设计问题

- 白底、蓝色企业后台风格
- 大量玻璃态半透明卡片
- 复杂图表把拓扑挤到次要位置
- 过多 KPI 数字抢走拓扑关注点
- 视觉重点不在中心节点
- 普通节点和中心节点差不多大
- 离线节点直接消失
- 节点标签过长导致画面杂乱

## 11. 给其他 AI 的页面生成提示词

下面这段可以直接作为提示词给其他 AI，用来生成同风格页面：

```text
Design a topology-first monitoring dashboard inspired by exo.

Requirements:
- dark near-black background with subtle technical grid
- center server node in the middle, glowing neon yellow
- compute nodes arranged radially around the center
- online nodes in neon green, offline nodes in muted gray
- terminal / sci-fi control panel aesthetic, not a corporate admin dashboard
- left summary rail with center server summary and cluster metrics
- top header with brand, live connection state, online node count, and add-node action
- clickable nodes that open a right-side detail drawer
- node labels should be short: hostname, CPU cores, GPU count
- center node should visually dominate the graph
- use restrained motion: flowing dashed links, soft pulses, subtle glow
- no glassmorphism, no purple theme, no marketing-style gradients, no KPI overload
- preserve strong information hierarchy: topology first, status second, details on demand

Tech preferences:
- Svelte 5
- D3 for radial topology rendering
- responsive on desktop and mobile
- supports SSE-driven live updates
```

## 12. 给其他 AI 的实现约束

如果你希望别的 AI 不只是“画得像”，还要“实现得像”，可以附加这些约束：

```text
Implementation constraints:
- use Svelte 5 components
- use a dedicated topology graph component
- use a dedicated node detail drawer component
- keep state model flat and explicit
- support initial fetch + SSE reconnect flow
- maintain stable node positions during data refresh
- center config should be visible in the layout, not hidden only in code
```

