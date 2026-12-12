# 校车智能调度平台与移动车队全栈套件 (School Bus Dispatch Platform & Fleet Suite)

<p align="center">
  <strong><a href="README.md">English</a></strong> |
  <strong><a href="README.fr.md">Français</a></strong> |
  <strong>简体中文</strong>
</p>

---

专为**中小型校车运营公司（Small-to-Medium School Bus Operators）**量身打造的现代化、全栈开源智能调度与实时车队管理系统。

### 🎯 适用规模与定位
- **日调度班次**：$< 2,000$ 趟次/天
- **员工/司机规模**：$< 1,000$ 人
- **核心定位**：极简部署、超低运行成本、开箱即用的端到端校车运营数字化解决方案。

---

## 🎬 产品功能演示视频

<p align="center">
  <img src="docs/media/intro-demo.gif" alt="School Bus Dispatch Platform — Morning Dispatch Storyline Demo" width="100%" />
</p>

<p align="center">
  <a href="docs/media/intro-demo.mp4"><strong>▶ 观看高清完整视频（含背景配乐 1280×720 MP4）</strong></a>
</p>

### 🔄 请假与替班全流程动画演示（3 大场景）
*实时展示 **Driver App（Company Office Chat）↔ Web 控制台（Approver AI Agent）** 的三类完整闭环：（1）司机找到替班与冲突检测（Option B）、（2）`<= 2 天` 无替班自动拆分 AM/PM 广播认领、（3）超期/人工发布或指定司机处理。您也可在 Web 端 **Time Off Requests → Workflow Demo** 中亲自交互体验。*

<p align="center">
  <img src="docs/media/timeoff-workflow-demo.gif" alt="请假与替班全流程动画演示（3 大场景）" width="100%" />
</p>

<details>
<summary><strong>📊 请假全生命周期状态机（Mermaid 流程图）</strong></summary>

```mermaid
flowchart TD
  Start(["司机提交请假\n（Office Chat 对话或表单）"]) --> Check["AI 自动识别线路与 AM/PM 班次\n+ 表单预览确认"]
  Check --> Branch{"替班、天数与提前期？"}

  Branch -- "已指定替班司机\n（档期冲突与 CDL 合规校验）" --> PeerWait["awaiting_peer_confirm\n（Option B：向替班司机发送确认卡）"]
  PeerWait -- "替班司机点击同意\n（预锁定 TemporaryAssignment）" --> PreApproved["pre_approved\n（SLA 截止: min(now+24h, 发车前2h)）"]
  PeerWait -- "替班司机拒绝（<= 2 天）" --> Seeking
  PeerWait -- "替班司机拒绝（> 2 天）" --> ManualPending

  Branch -- "未指定替班且 <= 2 天\n且未超远期阈值（90 天）" --> Seeking["seeking_coverage\n（自动拆分为 AM / PM 班次广播）"]
  Seeking -- "0 个班次被认领" --> Unclaimed["阶段 2 告警：\nBroadcasted · No Applicants"]
  Unclaimed --> ClaimSlot["其他司机认领班次\n（冲突与 CDL 校验通过）"]
  Seeking --> ClaimSlot
  ClaimSlot -- "部分认领（1/2）" --> Seeking
  ClaimSlot -- "全部认领（> 自动寻替班窗口）" --> PreApproved
  ClaimSlot -- "全部认领（<= 14 天自动窗口）" --> Approved

  Branch -- "超过远期阈值（默认 90 天 / 3 个月）\n或 > 2 天转人工审核" --> ManualPending["pending\n（需 HR 手工审批）"]
  ManualPending -- "进入请假前自动窗口\n（默认 <= 14 天 / 2 周前）" --> Seeking
  ManualPending -- "调度手动发布空缺\n或直接指定备用司机" --> Assigned["已分配替班司机\n（待 HR 最终审批）"]

  ManualPending -- "审批人点击 Hold On" --> OnHold["on_hold（暂缓处理）\n屏蔽自动寻替班与自动审批"]
  Seeking -- "审批人点击 Hold On" --> OnHold
  PreApproved -- "审批人点击 Hold On" --> OnHold
  OnHold -- "审批人点击 Release Hold" --> ManualPending

  PreApproved -- "到期无人工干预\n（24h SLA 自动转正任务）" --> Approved["approved（正式批准）"]
  PreApproved -- "审批人在 Approver AI Agent\n点击 Approve" --> Approved
  PreApproved -- "审批人点击 Reject" --> Rejected["rejected（已拒绝）"]
  Assigned -- "HR 批准" --> Approved
  Assigned -- "HR 拒绝" --> Rejected
  ManualPending -- "HR 批准 / 拒绝" --> Approved

  Approved --> Trajectory["Web Agent 保留原卡片并追加\n[Work Trajectory] 轨迹 + 通知司机端"]
  Rejected --> Trajectory
```

</details>

### 💳 费用报销与规则引擎全流程动画演示（3 大场景）
*实时展示 **Driver App ↔ Web 报销与政策控制台** 的三大完整闭环：（1）合规标准报销自动预批准与可配 SLA、（2）超额/证明类人工核验与 AI 预审、（3）Policies & Limits 与 AI 政策助手改规则。您也可在 Web 端 **Expense Reimbursements → Workflow Demo** 中亲自交互体验。*

<p align="center">
  <img src="docs/media/expense-workflow-demo.gif" alt="费用报销与规则引擎全流程动画演示（3 大场景）" width="100%" />
</p>

<details>
<summary><strong>📊 费用报销全生命周期与规则引擎（Mermaid 流程图）</strong></summary>

```mermaid
flowchart TD
  Start(["司机提交报销\n（单类别 + 同类多张收据）"]) --> SingleCheck{"是否单类别\n且金额有效？"}
  SingleCheck -- "混填多种类别" --> RejectSubmit["拦截拒绝（400）\n强制单张报销单仅限单一类别"]
  SingleCheck -- "校验通过" --> Eval["ExpensePolicyEvaluator 规则评估\n（共享发薪双周锚点、月/年限额、收据与证明校验）"]

  Eval --> AutoCheck{"autoPreApprove == true\n且未超限额、已附收据\n且无需通过证明？"}

  AutoCheck -- "是（如洗车费、玻璃水）" --> PreApp["pre_approved（自动预批准）\n隔离财务结算 · 观察期: now + 可配 SLA 天数"]
  AutoCheck -- "否（如路考费 / 超限额）" --> Pending["pending（默认视图：Pending Review）\n附带确定性违规/证明提示徽章"]

  PreApp -- "SLA 天数到期无干预" --> Approved["approved（正式批准）\n进入 Bi-Weekly Payroll 与 QuickBooks 导出"]
  PreApp -- "审核员提前点击 Approve" --> Approved
  PreApp -- "审核员点击 Reject" --> Rejected["rejected（已拒绝）"]

  Pending -- "HR / Fleet 权限隔离审核\n+ AI 预审 + 超额特批备注" --> Decision{"审核决定？"}
  Decision -- "批准 Approve" --> Approved
  Decision -- "拒绝 Reject" --> Rejected

  Policy["Policies & Limits + AI 政策助手\n（调整 SLA 天数 / 对话确认卡修改限额）"] -. "写入不可变审计日志:\nexpense_policy_audit_logs" .-> Eval
```

</details>

---

## 🌐 在线演示体验 (Live Demo)

系统提供全功能的在线 Demo 环境，无需本地安装即可直接体验调度中心、移动端及智能 AI 助理：

| 模块 | 在线体验地址 | 登录方式与操作说明 |
| :--- | :--- | :--- |
| **调度中心控制台 (`web`)** | [schoolbus.pcytech.ca](https://schoolbus.pcytech.ca/)<br>*(备用: [schoolbusdispatchapp.web.app](https://schoolbusdispatchapp.web.app/))* | 在登录页的 **Demo Access** 中点击 **Demo Admin**，即以运营管理员身份进入调度控制台。<br>*(注：访问 `/?mode=ai` 可直接以全屏独立 PWA 模式打开 AI 调度助手)* |
| **司机与跟车员端 (`driver_app`)** | [schoolbus.pcytech.ca/driver](https://schoolbus.pcytech.ca/driver)<br>*(备用: [schoolbusdispatchapp.web.app/driver](https://schoolbusdispatchapp.web.app/driver))* | 在登录界面点击下方的 **「Quick Demo Credentials」**（填充演示凭据）按钮即可自动填入演示账号（`driver1d` / `Dispatch2026!`），角色选择「Driver」或「Attendant」，点击 **Sign In** 即可进入排班看板、Pre-trip 检查与学生签到界面。 |
| **家长实时追踪端 (`parent_app`)** | [schoolbus.pcytech.ca/parent](https://schoolbus.pcytech.ca/parent)<br>*(备用: [schoolbusdispatchapp.web.app/parent](https://schoolbusdispatchapp.web.app/parent))* | 采用无密码安全验证码机制。在登录页面直接点击 **「Demo Phone」** 或 **「Demo Email」** 按钮自动填入，点击 **Continue** 后，在验证码输入页轻点黄色的 **「Dev Passcode (Tap to autofill)」** 即可自动填充验证码并登录，立即查看校车实时 GPS 地图轨迹与到站预计。 |
| **MCP 模型上下文协议端点** | `https://dispatch-api-kv7qum3dca-nn.a.run.app/api/mcp` | 标准 Anthropic MCP 协议服务端点，供 Claude Desktop、Cursor、Gemini 等外部 AI 客户端通过 MCP Token 接入直接对话调度系统。 |

---

## 📱 系统应用套件与主要功能列表

平台由一套深度协同的端到端应用矩阵组成，全面覆盖调度管理、一线司乘、学生家长及智能 AI 自动化运营：

### 1. 调度中心运营管理控制台 (`web`)
*基于 React + TypeScript + Tailwind CSS 构建的桌面与平板运营控制台，服务于调度员、车场主管、安全员与财务会计。*

- **Fleet Pulse 实时运营任务中心与个人自定义看板**：
  - **多用户实时同步概览**：基于 Firestore `onSnapshot` 实时汇总今日调度缺口（缺司机、缺车辆、未签到）、路线缺人缺车、待审批请假与替班缺口、学生事件、车辆故障、危险报告、费用报销及分级 **CDL 驾照到期汇总监视面板**（已过期、`<= 7 天`、`8–15 天`、`16–30 天`），点击卡片直达对应模块处理。
  - **按用户保存的卡片自定义（跨设备同步）**：支持进入 **Customize Cards** 模式自由隐藏不需要的卡片、通过拖拽或方向按钮调整卡片次序、随时恢复隐藏卡片或一键重置默认布局；配置按用户保存在 Firestore（`user_preferences`）并通过 `/api/dispatch/user-preferences/dashboard` 接口实现跨设备一致。
  - **左侧菜单固定主页入口**：**Fleet Pulse** 固定置顶于左侧导航栏（跨模块常驻），并在合规雷达页面提供一键返回按钮。
- **交互式排班调度工作台（Workbench / Card / Sheet 三模态）**：
  - **分栏工作台模式（Workbench Mode）**：左侧智能排队筛选待处理问题班次（缺司机、缺车辆、迟到签到、站点延迟、告警消息），右侧上方动态提供推荐处置动作（空驶距离智能优选司机、合规车辆分配、家长延迟告警），下方完整呈现班次详情、人车状态与站点乘降时间线。
  - **班次 AI 调度助手（Shift AI Copilot Window）**：内置于右侧详情面板顶部，默认绑定当前选中班次（`Target: Route ...`）。支持自然语言与快捷命令即时执行：
    - *指派司机*：`driver driver21` / `driver Alice` 智能模糊匹配人名、工号与数字编号并指派。
    - *指派车辆*：`vehicle 1001` / `bus 2021` 自动提取车号并校验合规状态指派。
    - *学生乘车状态*：`pickup Benjamin` / `dropoff Benjamin` / `absent Benjamin` 秒级更新站点名单状态。
    - *打卡状态流转*：`checkin` / `attendant checkin` / `checkout` 快捷签到签退。
    - *审计执行日志*：带色彩状态徽章的最近命令执行历史流，并内置 Gemini AI 问答回落。
  - **司乘双向 SMS 消息对话（Twilio 集成）**：
    - 司机与跟车员卡片旁提供专用 `[SMS]` 按钮（与内部应用内聊天并列）。
    - 交互式对话弹窗（`SmsConversationModal`）呈现该号码当天的双向互动时间线（包含 Twilio Webhook 实时接收的司乘回复消息）。
    - 提供 4 套常用快捷模板（签到提醒、路况晚点、紧急回电、出发前车检）、160 字符分段计量器及原生短信回落。
  - **一键车辆轨迹地图入口**：车辆编号旁配备一键导航地图按钮，快速打开实时轨迹与站点电子围栏。
  - **双阈值自动晚点告警（15 分钟与 45 分钟）**：在提醒设置中配置两级自动化家长短信/邮件通知。车辆晚点 15 分钟自动发出首条通知，达到 45 分钟自动升级发送第二条，全链路幂等防重。
- **动态替班与应急调度**：一键指派替班司机（Cover Driver）与跟车员，支持提前为已审批的请假安排替岗，避免临期发车缺人。
- **车队档案与资产管理**：完整录入车辆信息（车型、荷载人数、轮椅位支持、VIN 车架号、里程数、燃油类型），全面追踪车辆在线状态。
- **政府法定 6 个月安全检查与 SAAQ / CVOR 合规预警**：自动倒计时提醒半年度及年度法定车检。逾期未检或存在严重故障（Defects）的车辆，系统将自动在调度排班列表中隐藏或拦截，杜绝带病上路。
- **司机与跟车员合规资质档案**：商业驾照类别（CDL A/B/C/E/F）、体检证明、无犯罪记录及到期时间预警，超期自动标识警示。
- **线路规划与学生名单管理**：结构化停靠站点顺序、电子地理围栏、计划到站时刻、乘车学生名单及特殊照护需求（医疗/行动便利）。
- **包车业务（Charter Operations）全流程闭环**：
  - **大型多车组协同调度**：单次大型包车（如 10 辆校车出游）支持自动拆解为多个独立 Shift 车组（司机 + 车辆 + 跟车员），司机端仅呈现专属任务，系统独立追踪各组 Check In/Out 与逐站停靠时刻。
  - **司乘人员智能搜索指派**：快速搜索司机与跟车员档案，支持根据驾照等级、出勤状态与空闲时段精准指派。
  - **一键发布招募（Charter Route Openings）**：支持将未排定人车的包车班次一键发布至 Route Openings，在 Web 与 Driver App 中按 Charter 专属分类展示，供司机/跟车员自选接单申请（Claim）。
  - **四站往返标准行程与自定义编排**：内置研学出游“早上去程接送 + 下午返程接送”标准四阶段（出发学校接人 08:00 → 目的地送达 08:30 → 下午返程接人 15:00 → 学校送达 15:30）日程表，支持可视化增删改站点与时刻，多端毫秒级实时同步。
  - **透明薪资费率与考勤闭环（Payroll Sync）**：为包车配置专属司机费率、跟车员费率与 EI 工时；司机端签到打卡后即刻向司乘人员透视披露核定报酬，并自动生成独立的 Charter Payroll 待审条目写入审计日志。
- **薪资核算、双周工资单（Bi-Weekly Payroll）与 QuickBooks 导出套件**：
  - 灵活配置学区基准费率（School Board Base Rates）、司乘人员小时费率与单趟固定费率，结合顶层全局内存与本地缓存实现秒级加载。
  - 班次完成后自动核算当日实发薪资、法定节假日路线班次补贴（Statutory Holiday Credits）及已批准费用报销（Approved Expenses），全量数据写入 `payroll_logs` 审计日志。
  - **司机双周工时与薪酬明细弹窗（Details）及 PDF 账单**：支持按司机查看两周总工资、EI 可保工时、第 1 周/第 2 周分周对比及每日每趟班次明细（路线、AM/PM、打卡时间、单次金额与工时），支持一键导出矢量 **A4 PDF 账单**、**CSV** 与官方模板 **Excel (`.xlsx`)**。
  - **QuickBooks 与加拿大主流薪酬软件导出**：内置 4 种专业财务对接格式，支持一键导出 **QuickBooks Online (QBO)** `TimeActivity` CSV、**QBO 双周汇总 CSV**、**QuickBooks Desktop Canada** 原生 `.IIF` (`TIMEACT`) 工时文件，以及 **Wagepoint / ADP / Ceridian Powerpay (Canada)** 标准批处理 CSV（含 CRA/ROE EI 工时与免税报销）。
- **费用报销规则引擎与 AI 政策助手（Expense Policy Engine & AI Assistant）**：
  - **动态 HR / Fleet 规则与共享发薪双周**：支持按人统计固定发薪双周（与 Bi-Weekly Payroll 共享锚点）、自然月、自然年或单笔累计上限；严格执行 HR 与 Fleet 分组权限隔离，并写入不可变审计日志 `expense_policy_audit_logs`。
  - **自动预批准（Pre-Approved）与可配 SLA 观察期**：符合规则的标准报销单（如洗车费、玻璃水等）自动进入 `pre_approved`（不进入财务结算），在 **Policies & Limits** 可调的观察期（默认 5 个自然日）期满无人工干预后自动转为 `approved` 移交财务；报销页面默认定位到 **Pending Review**，并在顶部汇总卡片与筛选栏中提供 **Pre-Approved** 视图。含成绩/通过证明的条目（如 Road Test、Class 4 Knowledge Test）强制人工核验，不进入预批。
  - **单类型报销校验与 AI 预审**：强制单张报销单仅填报一种费用类型（支持同类型多张收据），审批弹窗展示确定性合规检查、AI Copilot 自然语言改规则确认卡片及按需触发的 AI 收据/软规则预审。
- **请假审批 AI Agent 窗口与 3 日全流程看板（Time-Off Approver AI Agent & Stage Tracker）**：
  - **全局独立 Approver AI Agent 窗口**：专为 `admin` 与拥有请假写入权限的审批人打造的全局可停靠/最大化 AI Agent 窗口（支持左右停靠、最小化胶囊、未读徽标与新事件提醒气泡）。基于 Firestore `onSnapshot` 事件驱动（零定时轮询），实时推送员工新提交请假、替班司机同意替班转为 **Pre-Approved**（24 小时 / 发车前 2 小时自动转正 SLA）以及带时间戳的 **Approve / Reject** 工作轨迹审计流。
  - **3 日阶段流水线与地区/车场覆盖率看板**：在请假管理页底部提供 **3-Day Pipeline & Stage Tracker**（追踪「已提交 → 替班匹配/已广播无申请人 → 预审通过 → 正式批准」四阶段瓶颈）与 **Regions & Yards Coverage**（按车场汇总 AM/PM 班次替班覆盖率）。
- **零延迟全局常驻缓存与虚拟滚动列表**：对线路、员工、车辆、学生、学校、车场、薪资费率、校历及公司通讯录启用顶层全局常驻缓存与 IndexedDB/`localStorage` 持久化，配合 `@tanstack/react-virtual` 虚拟滚动技术流畅渲染千级数据列表。
- **空缺线路发布与司机竞价（Route Bidding）**：调度员可一键发布空缺线路或临时增援班次，在线查看司机提交的接单申请与资历，快速择优定岗。
- **安全隐患、车辆缺陷与违规事件闭环**：车辆机械故障（Defects）、道路隐患（Hazards）及学生乘车违规行为（Student Incidents）快速立案、上传现场照片并跟踪维保维修闭环。
- **BusPlanner 线路导入与同步**：支持从 BusPlanner 同步 Staging 线路与站点数据，可视化比对线路差异，支持一键将预排线路无缝更新至正式运行班次中。
- **调度日常薪资审核工作台（Dispatch Daily Payroll）**：连接一线考勤打卡与财务薪资审计的每日结算控制台。支持按日期切换导航、大盘 KPI 指标汇总（总应发工资、EI 可保工时、待审核项、已同步财务项）、全生命周期状态过滤 (`Approved`、`Pending Approval`、`Pending Checkout`、`Rejected`)、角色与计费选项多维交集筛选、带留言原因审核/驳回，以及一键跳转财务部薪资台账。
- **全栈自动化 QA E2E 测试套件（`.agents/agents/qa-tester.md`）**：内置基于 Chrome DevTools 的自动化 QA 智能体，全面覆盖包车管理（Charter Trips）、路线网络（Route Network）、暂存路线（Staging Routes）及调度日常薪资（Dispatch Payroll）四大模块的完整 CRUD 交互、控制台 0 异常监控与后端 API 状态核验。
- **外部数据系统联动**：集中配置与管理 BambooHR 员工人事同步、Zonar GPS 历史行驶轨迹与怠速停靠点地图回放。
- **精细化 RBAC 权限管理体系**：基于角色的严密权限隔离，灵活配置调度员、主管、安全员、财务会计等不同岗位的菜单与读写权限。
- **Model Context Protocol (MCP) Token 安全管理**：在后台安全生成并管理带有效期的 MCP 访问密钥（SHA-256 哈希加密存储），授权外部 AI Agent 接入。

---

### 2. 司机与跟车员移动工作台 (`driver_app`)
*基于 Flutter 构建的跨平台移动端与 PWA 应用，供一线校车司机与跟车监护员随身使用。*

- **每日排班日程总览**：实时展示司机当天的早、午、晚班次时间表、车号、线路名称及预计出车时刻。
- **双周工时表与薪酬明细（Bi-Weekly Timesheet）**：底部导航栏与首页快捷区内置 **Timesheet** 页面，与后台双周工资单实时同步，直观展示两周总工资、EI 总工时、净发总额（含报销与节假日补贴）、Week 1 / Week 2 对比，以及按天分组的每日 Dispatch Shift 明细（路线号、AM/PM 班次类型、单次薪资金额与单次工时）。
- **一键出勤打卡（Check-In / Check-Out）**：出车前及收车后一键签到/签退，状态毫秒级同步至调度中心大屏幕。
- **包车任务卡片与闭环（Assigned Charter Trips）**：专属包车任务卡片，展示包车详情、乘务角色、客户备注；卡片直观呈现四站标准行程时刻表（#1 早上接人、#2 早上送达、#3 下午接人、#4 下午送达）；提供一键 Check In / Check Out、站点到达/离开时间打卡，签到后即时显示确认的司机/跟车员费率（如 `$150.00 • 5.0h EI`），并自动关联出车前车检及薪资结算。
- **逐站导航与到站时刻表**：按顺序展示全线停靠站点、计划到达时间、乘降学生数，集成路线地图指引。
- **学生乘降考勤打卡**：到站支持通过手动轻点或手机摄像头/条码扫码，即时完成学生上车、下车考勤标记，突出显示请假状态与特殊医护提醒。
- **Schedule 5 出车前安全检查（Pre-Trip Inspection）**：符合法规（MTO / SAAQ / CVOR）标准的车辆出车前数字点检清单，包含里程表录入、灯光、刹车、应急逃生门检查及隐患上报确认，未通过无法出车。
- **车辆缺陷与安全隐患实时报修**：随时上报车辆机械缺陷（刹车异响、车灯故障等）或道路突发险情，支持文字描述与拍照上传，调度中心第一时间接收报警。
- **空缺线路接单竞价（Route Bidding）**：司机可在移动端浏览调度发布的公开空缺线路与包车增援班次，查看薪资待遇并一键提交接单意向。
- **车队即时通讯与公司办公室 AI 礼宾对话（Fleet Chat & Company Office Concierge）**：与调度中心建立双向即时沟通，并内置可扩展的英/法双语 **Company Office Concierge** 对话窗口——自动识别员工明日 AM/PM 排班线路、校验替班司机档期冲突与驾照合规、生成请假表单预览卡、向指定替班司机推送交互式同意替班卡片，支持 2 天内未指定替班自动拆分 AM/PM 广播招人，并在预批准与正式批准时实时推送回执卡片。
- **智能推送通知（FCM Push Notifications）**：出车前定时任务倒计时提醒、车检督促通知以及调度中心临时发来的换车换线通知。
- **动态费用报销（Dynamic Expense Reimbursements）**：强制单类型报销（支持同类型多张收据），实时同步办公室最新规则限额文案与超额提醒，并支持 `Pre-Approved (5-Day Review)` 预批准状态跟踪。

---

### 3. 家长校车实时追踪端 (`parent_app`)
*基于 Flutter 构建的移动优先应用，采用 Gentler Streak Family Bento 治愈系深色设计，专为学生家长与监护人打造。*

- **免密码短信/邮箱安全验证码登录**：只需输入手机号或邮箱，通过 6 位动态验证码（OTP）即可一键安全免密登录，内置 Demo 凭证一键填入。
- **方案 C（Gentler Streak Family Bento）设计系统**：黑曜石底色（`#0B101D`）、校车暖黄（`#FACC15`）与薄荷绿（`#34D399`），信息卡片紧凑克制，释放 74% 以上屏幕区域保障全屏地图沉浸感。
- **三标签页清晰导航体系**：
  - **🏠 Bento（实时追踪）**：全屏动态地图结合平滑折线贴路吸附，提供秒级进站倒计时卡片（`< 2 MINS AWAY`）、微步进进度条、一键呼叫当班司机与极速请假快捷键。
  - **📅 Schedule（班次时刻）**：学校 Master 路线周计划与每日实际调度对比视图（如周一至周四 15:00 正常放学 vs 周五 13:00 提早放学），逐站时刻表与实时运营调整标注一目了然。
  - **📞 Support（调度客服中心）**：调度服务台标签页，支持与调度员双向实时在线沟通、24/7 短信热线指令指南模态框、一键应急呼叫及多子女快速切换。
- **纯家长视角的极简信息架构**：彻底去除内部运营线路代码（如 `OCDSB-001`），专注展示校车编号（如 `Bus #42`）、司机姓名及站点到站时间，杜绝信息过载与文字截断。
- **学生请假快速上报**：家长可直接在应用内为孩子报备早班或午班缺勤，调度中心及当班司机手机端即刻同步，免去司机空等。
- **多子女家庭一键切换**：多孩家庭可在同一应用内无缝切换查看不同孩子的上下学班次与接送状态。
- **乘车状态实时指示**：清晰的生命周期状态徽标（`SCHEDULED` 计划中、`EN_ROUTE` 运行中、`APPROACHING` 即将到站、`BOARDED` 已上车、`DROPPED_OFF` 已送达、`ABSENT` 请假缺席）。
- **个性化到站通知提醒**：可自由配置车辆即将进站提醒（如提前 5 分钟）、安全上车通知及安全到校/到家送达通知（支持短信、邮件与 Push 推送）。

---

### 4. AI 智能调度助手与 MCP 开放协议
*支持语音交互的智能化运营助理与开放 Agent 协议接入层。*

- **对讲机式语音交互**：支持 Web Speech 实时语音听写识别与高品质神经网络语音朗读（TTS），调度员动动嘴即可完成高频操作。
- **双引擎协同架构**：
  - *零成本本地语义引擎*：0 令牌消耗；毫秒级正则与 Firestore 本地查询，极速响应排班查询、缺人路线、车辆状态及薪资总览。
  - *生成式 Gemini 大模型引擎*：在处理复杂调度逻辑、长文本排班建议及全局统计分析时自动无缝接管。
- **动态交互式操作卡片（ActionCards）**：对话直接输出可点击操作的卡片组件，支持在对话流中一键确认换人换车、查看事故详情及查阅薪资明细。
- **标准 Anthropic Model Context Protocol (MCP)**：提供标准 `/api/mcp` 端点与本地 stdio 服务，允许 Claude Desktop、Cursor、Gemini CLI 等外部 Agent 安全读取调度班次、核验人员合规资质并执行排班指令。

---

### 5. 高性能 Go 后端微服务 (`server`)
*运行于 Google Cloud Run 上的企业级 Go 微服务，兼具毫秒级响应速度与无服务器弹性伸缩能力。*

- **Clean 架构与 CQRS 设计**：基于 Go 1.24+ 与 Chi 路由构建高并发 REST API，针对高频移动端遥测及 WebSocket 流式监听深度优化。
- **免登录邮箱审批工作流**：深度集成 Twilio SendGrid / Amazon SES 邮件 Webhook，员工发邮件即可请假，主管在工作邮箱内点击签名链接 1 秒完成审批。
- **Twilio 双向短信网关与 Webhook 通道**：稳定下发家长登录验证码、突发路况延迟告警，提供完整的司乘双向短信 API（`POST /api/sms/send`, `GET /api/sms/history`）并集成 Webhook（`POST /api/integrations/twilio/sms-inbound`）实时自动接收司乘人员手机发回的回复。
- **实时 API 版本号与健康监控**：提供公开的 `/api/version` 与 `/health` 端点，透明返回当前运行版本（`v1.0.8`）、服务模式与时间戳。
- **多源数据整合管道**：后台自动对接 BambooHR 员工花名册、Zonar GPS 车辆轨迹与怠速分析、BusPlanner 站点排班排线。
- **Google BigQuery 冷热数据归档**：定时将已完成的历史班次、考勤打卡日志与薪资记录归档至 BigQuery，保障数据合规留存、长期审计与海量数据低成本分析。

---

## 🌟 核心优势与关键特性

### 1. 极低运行成本（Serverless 云原生）
- 基于 **Firebase + Google Cloud Run** 架构构建，完全按需计费（Pay-as-you-go）。
- 在非运营高峰期自动缩容至零，中小型车队日常运营的基础设施云服务开销极低。

### 2. 全生命周期闭环运营覆盖
- **每日调度台**：早班、午班、晚班排班排线，实时监控出勤与运行状态。
- **线路与学生管理**：停靠站点、上下车名单、家庭地址与学校对应关系。
- **员工与车辆档案**：驾驶员 CDL 商业驾照资质预警、车辆档案与状态。
- **薪资费率与日常 Payroll**：自定义小时费率、单趟费率，出勤确认后直接输出精准财务工时与对账。
- **安全与运营事件闭环**：第一时间收集并处理车辆故障（Defects）、道路隐患（Hazards）及学生行为违规事件（Student Incidents）。

### 3. 全局实时数据流（Real-time Everywhere）
- 全系统所有关键页面均深度集成实时数据推送（Firebase Firestore onSnapshot / WebSockets）。
- 包括车站车辆进出、学生上下车打卡、紧急请假、调度排班看板、事故事件上报，**无需手动刷新页面，全员毫秒级状态同步**。

### 4. 零登录邮箱自动化审批工作流（Frictionless Email Actions）
- **员工免登录请假**：司机或跟车员无需登录 App 或 Web 终端，直接使用系统认证的个人/工作邮箱发送请假邮件即可自动发起申请。
- **HR 邮件内一键直批**：HR/主管无需登录后台，在公司邮箱收到的通知邮件中直接点击「Approve」或「Reject」安全链接，即可完成秒级审批。

### 5. 智能推送通知（Firebase Cloud Messaging）
- 自动向司机端 App 推送定时任务提醒：出车前提醒、签到打卡（Check-in）提醒、出车前车检（Pre-trip Inspection）督促，确保合规运营。

### 6. 提前替班与替岗智能调度
- 当员工提前请假获批后，调度员可在排班工作台中提前预约指派替班司机（Cover/Substitute Drivers），消除运营盲区与临期缺勤风险。

### 7. 完善的车辆全生命周期与维保管理
- **政府法定 6 个月安全检查**：强效跟踪年检与半年检到期日，超期自动预警。
- **日常维保联动**：日常机油更换、刹车轮胎磨损、故障报修闭环跟踪，维护中的车辆自动从可用排班列表中联动下架。

### 8. 内置运营实时通讯（Real-time Chat）
- 调度中心与车场运营、车队司机之间内置安全可靠的实时即时通信通道，保障突发路况与运营变更即时触达。

### 9. 双引擎 AI 智能调度助手与全功能语音交互 (Dual-Engine AI Copilot & Voice I/O)
- **双引擎智能架构**：
  - **零令牌内置语义引擎 (Zero-Cost Built-in Engine)**：无需消耗 LLM API Token，对车队排班总览、缺司机班次、车辆档案、学生安全违规记录、人事档案、请假与报销等高频操作提供毫秒级、0 成本精准响应。
  - **生成式 Gemini 大模型引擎**：在用户配置 API Key 且进行复杂运营逻辑咨询或长文本推理时无缝调用，具备按用户额度限制与防止透支的配额管控体系。
- **可交互结构化操作卡片 (ActionCards)**：AI 不仅返回文字，还会在对话中动态渲染可点击交互的数据卡片（派班总览、确认指派、车辆档案、学生事故报告、薪资费率与报销卡片）。
- **多语言语音双向交互 (Voice I/O)**：
  - 支持基于 Web Speech API 的实时语音听写输入（普通话、英语、法语）。
  - 支持高品质自动朗读播放（TTS 语音播报回复），方便调度员在忙碌时免打字操作。
- **移动端轻量独立 PWA 模式**：
  - 支持通过浏览器直接安装为桌面/手机 App；
  - 访问 `/?mode=ai` 可直接进入全屏纯净版 AI 助手，在手机上如同随身对讲助理般随时随地语音调度。
- **iOS Siri 快捷指令与 Android 语音助手**：
  - 提供专用 `/api/assistant/shifts/today`（零 AI 消耗极速直查）与 `/api/assistant/chat` 接口，使用在 **系统设置 → Voice Assistant** 一键生成的个人访问令牌鉴权。
  - 严格基于角色隔离数据范围：调度与办公人员播报全车队班次汇总，司机与随车员仅播报本人名下的今日班次。

### 10. Model Context Protocol (MCP) 模型上下文协议集成
- **原生支持 Anthropic MCP 标准**：内置标准化 MCP Server（支持本地 Stdio 独立可执行程序 `cmd/mcp` 以及标准 HTTP MCP 端点 `/api/mcp`）。
- **外部 AI Agent 无缝接入**：外部 AI 工具（如 Claude Desktop、Cursor、Gemini CLI 或自主 Agent）可通过 MCP 协议直接与校车调度系统握手，执行安全读取班次、查询空缺路线、核查车辆驾照合规性及下发调度指令。
- **安全隔离与 Token 鉴权**：在系统的 **系统设置 (Settings)** 页面支持自主生成带有效期的专用 MCP Token，采用 SHA-256 哈希安全存储，严格遵循当前操作员的 RBAC 角色权限。

### 11. 极简差量 RBAC 架构与零额外开销行级安全 (Row-Level Security)
- **彻底极简 Token 声明架构（Role + Overrides 差量）**：覆盖 12 个角色跨 34 个功能模块。严格遵守 Firebase Auth 1000 字节自定义声明上限，Token Claims 仅存储员工基础 `role` 及与默认基准存在差异的 `ovr` 差量配置（体积通常 < 50 字节），杜绝多次数据库回查。
- **生产级行级安全规则 (`firestore.rules`)**：依托内存零计费匹配，实现严密的数据所有权校验：
  - **业务表单行级隔离**：司机与跟车员仅能读取与提交属于本人创建的请假单、车辆故障报修、学生违纪事件、道路隐患报告、钥匙领用及费用报销，严禁跨人查看与全表拉取。
  - **派工与路线范围受限**：一线司乘仅能获取指派给自身工号的路线、站点乘车学生及当日派工班次（`myEmployeeId in assignedEmployeeIds`）。
  - **财务与密钥集合隔离**：工时审批表 (`dispatch_payrolls`) 仅允许调度员审批、财务专员只读；所有系统密钥、集成临时暂存集合对任何前端客户端完全拒绝访问。

### 12. BigQuery 冷热数据归档与灾备
- 运行期活跃数据存放于 Firestore 保证高性能与毫秒级推送；
- 历史调度记录、出勤日志与审批数据自动归档至 Google BigQuery，既兼顾了日常数据库的高效率与低开销，又满足合规审计、商业分析与数据防丢要求。

### 13. BusPlanner Staging 线路
- **Staging Routes** 只读展示从 BusPlanner 拉下来的班次、站点和学生。这个页面不安排司机、车辆或跟车员。
- 有写权限的调度员可以把一条 staging 线路复制到当前线路。已经安排好的人员保持不变。
- 只有打开 BusPlanner 同步之后，才会按生效日自动复制。每个班次在生效日前一个工作日的美东时间上午 9:00 写入。若前一天是周末，则提前到周五上午 9:00。旧班次周末仍按原计划运行，并在生效日的前一个日历日停用。
- 同步关闭时，演示模式会在每周一上午 9:00 重建 5 条示例 staging 线路。这些示例不会自动复制到正式线路。BusPlanner 默认地址是 `https://school.mybusplanner.ca`。

### 14. 外部数据同步与 Zonar 车辆轨迹
- **External Data Sync** 集中管理 BambooHR、Zonar 和 BusPlanner。密码和 API 密钥只留在服务器上，不会返回给浏览器。
- BambooHR 同步只读取员工资料。Zonar 的 GPS 轮询和线路回写是两个独立开关。线路数据先在本地预备，只有打开线路同步后才会发给 Zonar。
- 调度站点地图可以在 Zonar 同步已开启时，画出该车当天的行驶轨迹和怠速停留点。

---

## 核心架构与技术栈

| 模块 | 技术选型 | 说明 |
| :--- | :--- | :--- |
| **司机端应用 (`driver_app`)** | **Flutter (Android / iOS / Web)** | 排班查看、出车签到、Pre-trip 检查、学生上下车扫码、实时调度提醒 |
| **家长端应用 (`parent_app`)** | **Flutter (Android / iOS / Web)** | 免密验证码快速登录、校车实时位置地图追踪、到站 ETA 预计、学生请假通知 |
| **调度台桌面前端 (`web`)** | **React + TypeScript + Vite + Tailwind CSS** | 高信息密度看板、排班排表、BusPlanner staging、临时替换、车辆与员工合规管理、AI Copilot 语音调度台（支持 PWA 独立安装） |
| **后端 API 服务 (`server`)** | **Go (Golang 1.24+) + Chi Router** | 高性能微服务（CQRS 架构、Twilio 短信、BusPlanner staging、Zonar GPS、ETA 路径计算、实时审计与认证、双引擎 AI Copilot） |
| **MCP 标准协议服务 (`server/cmd/mcp`)** | **Go + Anthropic MCP SDK** | 标准 Model Context Protocol 服务端，支持外部 Claude Desktop / Cursor / 自主 Agent 接入安全执行调度操作 |
| **云端数据与通信** | **Firebase / Firestore / Cloud Storage / Cloud Run** | 实时推送、分布式事件驱动同步、全自动缩容至 0 的无服务器托管 |
| **数据仓库与冷备** | **Google BigQuery** | 历史调度与出勤数据长期安全归档分析 |

---

## 项目 Monorepo 目录结构

```text
DispatchFirebase/
├── driver_app/                          # 司机端 Flutter 应用 (移动端与 Web)
│   ├── lib/
│   │   ├── core/                        # 网络层、鉴权拦截器与离线存储
│   │   ├── features/                    # 班车排班、工时薪资、包车、即时通讯、安全检查等
│   │   └── firebase_options.dart.example# Firebase 客户端配置模板
│   ├── test/                            # 核心业务 P0-P2 单元测试套件 (49+ 测试用例)
│   ├── TESTING.md                       # 多语言单元测试指南 (中/英/法)
│   └── web/firebase-messaging-sw.js.example # Web 推送 ServiceWorker 模板
├── parent_app/                          # 家长端 Flutter 应用 (实时校车追踪与到站提醒)
│   ├── lib/                             # 地图图层、BLoC 状态机、Bento 卡片与设置弹窗
│   ├── test/                            # 核心业务 P0-P2 单元与 Widget 测试套件 (51 测试用例)
│   └── TESTING.md                       # 家长端测试指南 (中/英/法)
├── web/                                 # 调度台 React + Vite 前端应用
│   ├── .env.example                     # Web 端环境变量模板
│   └── src/                             # 控制台页面、组件、AI Copilot 与状态管理
├── server/                              # Go 后端 API 服务
│   ├── cmd/server/main.go               # Web API 服务入口
│   ├── cmd/mcp/main.go                  # Anthropic MCP 服务端程序入口
│   ├── cmd/seed/main.go                 # 初始主数据与测试数据生成工具
│   └── internal/                        # 认证、仓储层、ETA、邮件/短信服务、AI 调度引擎与 MCP 处理器
├── docs/                                # 架构图、技术规范、测试指南 (testing-guide.md) 与运营手册
├── deploy/                              # Google Cloud Run 部署脚本与 Docker 配置
├── scripts/                             # 自动化版本号递增与发布脚本
├── pcyweb/                              # 承运商伙伴公共门户与 Web 视图
├── design-demos/                        # UI/UX 原型设计与交互 Demo
├── .env.example                         # 后端与全系统环境变量模板
├── firestore.rules                      # Firestore 安全规则
├── README.md                            # 英文主说明文档
├── README.fr.md                         # 法语说明文档
└── README.zh-CN.md                      # 中文说明文档
```

---

## 快速上手与本地配置指南

本项目已对生产环境凭据进行彻底解耦，请按以下步骤配置您的开发环境。

### 1. 后端环境配置 (`server`)

1. 复制根目录环境变量模板：
   ```bash
   cp .env.example .env
   ```
2. 编辑 `.env` 文件，填入您的配置（本地开发使用默认参数即可）。
3. 启动 Go 后端服务：
   ```bash
   cd server
   go run ./cmd/server
   ```
   服务将监听 `http://localhost:8080`。
4. *(可选)* 启动本地独立 MCP Server：
   ```bash
   cd server
   go run ./cmd/mcp
   ```

---

### 2. 司机端配置与运行 (`driver_app`)

1. 配置 Firebase：
   - **方式 A (推荐)**：在 `driver_app` 根目录执行 `flutterfire configure` 自动关联您的 Firebase 项目。
   - **方式 B**：复制模板文件并填入凭据：
     ```bash
     cd driver_app
     cp lib/firebase_options.dart.example lib/firebase_options.dart
     cp web/firebase-messaging-sw.js.example web/firebase-messaging-sw.js
     ```
2. 获取依赖并启动应用：
   ```bash
   flutter pub get
   flutter run -d chrome  # 或运行于 Android / iOS 模拟器
   ```

---

### 3. 家长端配置与运行 (`parent_app`)

家长端无需直接集成 Firebase SDK，直接连接 Go 后端 API：

```bash
cd parent_app
flutter pub get

# 本地调试 (默认连接 http://localhost:8080)
flutter run -d chrome

# 生产环境编译 (自定义后端 API 地址)
flutter build web --dart-define=API_BASE_URL=https://your-api-domain.com
```

---

### 4. 调度台控制中心 (`web`)

1. 配置环境变量：
   ```bash
   cd web
   cp .env.example .env.local
   ```
2. 启动前端 Vite 开发服务器：
   ```bash
   npm install
   npm run dev
   ```
   在浏览器访问 `http://localhost:3000`。

---

## 安全与开源规范

- **凭证安全**：请**切勿**将包含真实密钥的 `serviceAccountKey.json`、`firebase_options.dart`、`.env` 提交至代码仓库。所有此类文件已被 `.gitignore` 严格排除。
- **全链路严密 API 鉴权（零后门设计）**：Go 后端微服务全面废除静态明文 Mock 令牌（`mock-token-*`、`mock-admin-token-*`），所有受保护接口强制校验服务端私钥签名的 HMAC-SHA256 MCP 令牌（`dsp_mcp_...`）或经过验证的 Firebase ID 令牌。已被停用的员工账号（`is_active = false`）在服务端全链路直接返回 `403 Forbidden`。废除通过请求头（如 `X-User-Role`）提升角色的逻辑，严格基于数据库鉴权。
- **客户端安全会话与离线降级防护**：Flutter 司机端通过 `AuthenticatedHttpClient` 拦截器透明注入签名 Bearer 令牌并自动过滤遗留假令牌；离线演示降级严格仅在网络/传输中断（`transportFailed == true`）时启用，服务端主动返回错误（HTTP 401/403）时强制阻断登录并提示停用状态；离线会话完整保留本地已有的真实令牌（Firebase JWT 或 HMAC MCP），避免真实凭据被擦除；默认演示账号统一对齐种子工号 `EMP-2001`（David Miller），解决设备推送注册接口（`/api/public/devices/register`）的一致性鉴权校验。
- **公共接口防护与防伪造限流**：路线班次详情、设备注册、交车出场、车辆点检上传均纳入受保护守卫；匿名公开接口仅限学校、场站等只读目录，且具备基于真实客户端 IP 的限流与防伪造机制。
- **Firestore 生产级规则与行级防泄露**：内置完整的生产级 `firestore.rules`，通过内存动态裁决模块覆盖与行级所有权（零额外读计费）；客户端严格配合使用 `where('employeeId', '==', id)` 定向检索，彻底避免越权与数据泄露。
- **对接密钥**：BusPlanner、Zonar、BambooHR 的凭据，以及 BusPlanner staging 集合，只允许 API 读取。Firestore 规则拒绝浏览器访问。
- **MCP Token 安全**：MCP Token 存储于 Firestore 私有集合中并采用安全加盐哈希，客户端只在生成时可见一次，避免长效明文泄露。

---

## 🛠️ 运维与数据生命周期管理指南

- 🧪 **[Monorepo 统一测试指南与浏览器 QA 智能体](docs/testing-guide.md#简体中文)**（[English](docs/testing-guide.md#english) | [Français](docs/testing-guide.md#français)）：
  - **全项目测试唯一可信指南**：涵盖调度 Web 端（79 个 Vitest 测试）、司机端移动 App（49 个 Flutter 测试）、家长端 App（51 个 Flutter 测试）以及浏览器自动化端到端测试智能体（[`.agents/agents/qa-tester.md`](.agents/agents/qa-tester.md)）。
  - 各端专项指南直达：[Web 单元测试说明](docs/unit-test-instructions.md)、[司机端测试指南](driver_app/TESTING.zh.md) 与 [家长端测试指南](parent_app/TESTING.zh.md)。
- 📘 **[Firestore TTL 与 Cloud Scheduler 自动化归档配置指南](docs/firestore-ttl-cloud-scheduler-instructions.md#简体中文)**（[English](docs/firestore-ttl-cloud-scheduler-instructions.md#english) | [Français](docs/firestore-ttl-cloud-scheduler-instructions.md#français)）：
  - Google Cloud 控制台中的 Firestore 自动过期（TTL）规则设置说明。
  - Cloud Scheduler 唯一聚合归档任务（`/api/admin/archive/sync-all`）配置步骤，一键归档班次、流水日志及过期请假单，实现超低云端运行开销。
  - Firestore 热存储与 BigQuery 冷存储的双引擎无感知智能路由与兜底机制。
- 🤖 **[本地 AI 模型配置向导 (Ollama + Qwen 3.5 2B)](docs/local-ai-ollama-setup-guide.md#简体中文)**（[English](docs/local-ai-ollama-setup-guide.md#english) | [Français](docs/local-ai-ollama-setup-guide.md#français)）：
  - 面向 Linux / Oracle Cloud 免费 ARM 虚拟机的完整安装教程（`zstd`、Ollama、`qwen3.5:2b` 关闭思考模式 `think: false`）、本地开发 SSH 端口转发隧道以及 **系统设置 → Test AI Connection** 一键连通性测试说明。
- 🎙️ **[语音助手接入指南（iOS Siri & Android）](docs/voice-assistant-setup-guide.zh-CN.md)**（[English](docs/voice-assistant-setup-guide.md) | [Français](docs/voice-assistant-setup-guide.fr.md)）：
  - 介绍如何通过 **系统设置 → Voice Assistant** 生成个人访问令牌，并在 iOS Siri 快捷指令与 Android HTTP Shortcuts / MacroDroid 中免提查询今日班次（含严格的 RBAC 权限隔离）。
- 📄 **[车队运营与调度手册 (PDF)](docs/operations-manual-zh.pdf)**（[Word 文档](docs/operations-manual-zh.docx) | [English PDF](docs/operations-manual-en.pdf) | [Français PDF](docs/operations-manual-fr.pdf)）：面向调度员、安全主管与车队管理人员的完整日常运营作业指导规范。

---

## 开源许可证 (License)

本项目基于 [MIT 许可证](LICENSE) 开源。
