# 语音助手接入指南（iOS Siri & Android）

**语言：** [English](voice-assistant-setup-guide.md) | [Français](voice-assistant-setup-guide.fr.md) | 简体中文

本指南介绍如何将 **iOS Siri 快捷指令（Shortcuts）** 与 **Android 快捷方式 / 桌面小组件** 接入 Dispatch API，实现免提语音查询今日班次（Shifts）。

## 基于角色的权限隔离（RBAC）

每次请求均通过个人访问令牌（`Authorization: Bearer dsp_mcp_...`）进行身份认证，并在 API 服务端实时校验 Firestore 中的员工在职状态与角色权限：

- **车队调度与办公角色**（`admin`、`dispatcher`、`manager`、`supervisor`、`office staff`、`fleet`、`studentcare`、`HR`、`payroll`、`training`，或拥有 `dispatch` 读取权限的用户）：
  - 返回目标日期的全车队汇总（总班次数、AM / Midday / PM 分布、未分配班次数、已签到人数、红灯告警数）。
  - 如需仅听取本人排班，可在 URL 中附加 `?scope=mine`。
- **一线车组角色**（`driver`、`helper` / `attendant`）：
  - 严格限定仅返回**本人名下分配的班次**（路线号、班次时段、首站时间、车辆编号），绝不会暴露其他司机的排班信息。
- **已停用或无权限账号**：
  - 立即返回 `403 Forbidden`。

---

## 第一步：生成个人访问令牌（Token）

1. 登录 Dispatch Web 管理台，进入 **设置（Settings）** 页面。
2. 向下滚动至 **Voice Assistant (iOS Siri & Android Shortcuts)** 卡片。
3. 选择有效期（`30 天`、`90 天` 或 `365 天`），点击 **Generate My Token**。
4. 点击 **Test Today**，可在网页端直接预览当前账号角色对应的语音播报文本。
5. 点击 **Copy Bearer** 复制完整请求头值（`Bearer dsp_mcp_...`）。

---

## 第二步 A：iOS 配置（苹果「快捷指令」+ Siri）

### 方案 1：极速直查「今日班次」（推荐 —— 零 AI 额度消耗）

打开 iPhone 自带的 **「快捷指令 (Shortcuts)」** App，点击右上角 **`+`** 新建：

1. **获取 URL 内容**（`Get Contents of URL`）
   - URL：`https://<你的API域名>/api/assistant/shifts/today`（法语播报请加 `?lang=fr`）
   - 方法（Method）：`GET`
   - 请求头（Headers）：添加 `Authorization` = `Bearer <你的Token>`（⚠️ `Bearer` 后必须保留一个英文空格）
2. **从输入获取词典**（`Get Dictionary from Input`）
   - 输入：`URL 的内容`
3. **获取词典值**（`Get Dictionary Value`）
   - 获取 `值`（Value），键（Key）填写全小写的：**`reply`**
   - 词典：选择第 2 步输出的词典
4. **朗读文本**（`Speak Text`）
   - 文本：选择第 3 步输出的 `词典值`
5. **显示结果**（`Show Result`）*（推荐）*
   - 结果：选择 `词典值`（语音播报同时在屏幕上显示文字，方便查看路线号与时间）
6. 将快捷指令重命名为 **`Today Shifts`**（或 **`今日班次`**）。

配置完成后，对 iPhone / Apple Watch / AirPods / CarPlay / HomePod 说：**“Hey Siri, Today Shifts”**（或 **“嘿 Siri，今日班次”**）即可播报。

### 方案 2：自然语言语音提问（支持自由对话）

新建包含以下 6 个动作的快捷指令：

1. **听写文本**（`Dictate Text`，建议将“停止聆听”设为 *暂停后*）。
2. **获取 URL 内容**（`Get Contents of URL`）
   - URL：`https://<你的API域名>/api/assistant/chat`
   - 方法：`POST`
   - 请求头：`Authorization` = `Bearer <你的Token>`
   - 请求体：`JSON` -> 添加文本字段 `text` = `听写文本`
3. **从输入获取词典** -> `URL 的内容`
4. **获取词典值** -> 键 `reply`
5. **朗读文本** -> `词典值`
6. **显示结果** -> `词典值`

重命名为 **`Dispatch Assistant`**。询问今日/明日/昨日班次数量或个人排班时（如 *“How many shifts today?”*、*“How many shifts tomorrow?”*、*“My shifts today”*）会自动走极速直查通道；调度或管理层提出其他复杂业务问题时会自动转交 AI Copilot 回答。

---

## 第二步 B：Android 配置（HTTP Shortcuts / MacroDroid）

### 方案 1：HTTP Shortcuts（免费开源 —— 桌面一键图标 / 通知栏快捷开关）

1. 在 Google Play 或 F-Droid 安装 **HTTP Shortcuts**。
2. 点击 **`+`** -> **Regular HTTP Shortcut**。
3. 填写配置：
   - **Name**：`Today Shifts`
   - **Method**：`GET`
   - **URL**：`https://<你的API域名>/api/assistant/shifts/today`（法语加 `?lang=fr`）
   - **Headers**：`Authorization` = `Bearer <你的Token>`
4. 在 **Response Handling** 中选择：
   - 显示方式：**Show Dialog** 或 **Show Toast**
   - 或在 **Scripting -> Run on Success** 中提取 `reply` 弹窗显示：
     ```javascript
     const data = JSON.parse(response.body);
     showDialog(data.reply, "Today's Shifts");
     ```
5. 长按该快捷方式 -> **Place on Home Screen** 添加到手机桌面，或添加到下拉快捷设置磁贴（Quick Tile）。

### 方案 2：MacroDroid / Tasker（支持语音唤醒 + TTS 语音播报）

1. 创建宏，触发器选择 **桌面小组件**、**蓝牙耳机按键** 或 **Google Assistant Routine**。
2. 添加 **HTTP Request** 动作：
   - `GET https://<你的API域名>/api/assistant/shifts/today`（或 `POST /api/assistant/chat`，Body 为 `{"text": "[voice_input]"}`）
   - 请求头：`Authorization: Bearer <你的Token>`
   - 将返回 JSON 中的 `reply` 字段保存到字符串变量。
3. 添加 **Speak Text** 动作，朗读提取出的 `reply` 变量内容。

---

## 接口说明

| 接口路径 | 方法 | 用途 | 返回关键字段 |
| --- | --- | --- | --- |
| `/api/assistant/shifts/today` | `GET` | 极速直查今日（`America/Toronto` 时区）班次汇总。支持 `?lang=en\|fr`、`?scope=mine`。 | `reply`, `summary` |
| `/api/assistant/shifts?date=YYYY-MM-DD` | `GET` | 极速直查指定日期班次汇总。 | `reply`, `summary` |
| `/api/assistant/chat` | `POST` | 自然语言语音查询（`{"text": "...", "lang": "en"}`）。班次统计走直查快路径，复杂问题走 AI Copilot。 | `reply`, `source` |

---

## 常见问题排查

| 现象 | 常见原因 | 解决方法 |
| --- | --- | --- |
| `401 Unauthorized` | `Bearer` 后漏了空格，或 Token 已过期 | 返回 Web 设置页 -> Voice Assistant 重新点击 **Copy Bearer** |
| `403 Forbidden` | 账号已停用，或当前角色无权查看班次 | 在 Web 管理台确认员工在职状态与角色权限 |
| 无法提取 `reply` 字段 | HTTP 方法选错或 URL 路径不完整 | 确认 URL 结尾为 `/api/assistant/shifts/today`（`GET`）或 `/api/assistant/chat`（`POST`） |
