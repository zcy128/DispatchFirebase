# Voice Assistant Setup Guide (iOS Siri & Android)

**Languages:** English | [Français](voice-assistant-setup-guide.fr.md) | [简体中文](voice-assistant-setup-guide.zh-CN.md)

This guide explains how to connect **iOS Siri Shortcuts** and **Android Shortcuts / Widgets** to the Dispatch API so users can check today's shifts hands-free.

## Role-Based Permission Scoping

Every request is authenticated with a Personal Access Token (`Authorization: Bearer dsp_mcp_...`) and validated against live Firestore employee status and permissions on the API server:

- **Fleet & Office Roles** (`admin`, `dispatcher`, `manager`, `supervisor`, `office staff`, `fleet`, `studentcare`, `HR`, `payroll`, `training`, or any user with `dispatch` read access):
  - Receives fleet-wide totals for the target date (total shifts, AM / Midday / PM breakdown, unassigned shifts, checked-in count, red alert count).
  - Can optionally pass `?scope=mine` to hear only their own assigned shifts.
- **Crew Roles** (`driver`, `helper` / `attendant`):
  - Strictly scoped to **only their own assigned shifts** for the target date (route numbers, shift type, first stop time, unit number). Other drivers' shifts are never exposed.
- **Deactivated or Unauthorized Accounts**:
  - Rejected immediately with `403 Forbidden`.

---

## Step 1: Generate Your Personal Access Token

1. Sign in to the Dispatch Web Console and open **Settings**.
2. Scroll to **Voice Assistant (iOS Siri & Android Shortcuts)**.
3. Select a validity period (`30 days`, `90 days`, or `365 days`) and click **Generate My Token**.
4. Click **Test Today** to preview the exact spoken reply for your role.
5. Click **Copy Bearer** to copy `Bearer dsp_mcp_...`.

---

## Step 2A: iOS Setup (Apple Shortcuts + Siri)

### Option 1: Instant "Today's Shifts" Shortcut (Recommended — Zero AI Cost)

Open the Apple **Shortcuts** app and tap **`+`**:

1. **Get Contents of URL**
   - URL: `https://<your-api-host>/api/assistant/shifts/today` (append `?lang=fr` for French)
   - Method: `GET`
   - Headers: Add `Authorization` = `Bearer <your-token>` (include the space after `Bearer`)
2. **Get Dictionary from Input**
   - Input: `Contents of URL`
3. **Get Dictionary Value**
   - Get `Value` for key: `reply` (all lowercase)
   - Dictionary: output of step 2
4. **Speak Text**
   - Text: `Dictionary Value`
5. **Show Result** *(recommended)*
   - Result: `Dictionary Value`
6. Rename the shortcut to **Today Shifts** (or **Quarts aujourd'hui**).

Now say: **"Hey Siri, Today Shifts"** on iPhone, Apple Watch, AirPods, CarPlay, or HomePod.

### Option 2: Natural-Language Voice Shortcut (Ask Anything)

Create a shortcut with these 6 steps:

1. **Dictate Text** (set *Stop Listening* to *After Pause*).
2. **Get Contents of URL**
   - URL: `https://<your-api-host>/api/assistant/chat`
   - Method: `POST`
   - Headers: `Authorization` = `Bearer <your-token>`
   - Request Body: `JSON` -> Add Text field `text` = `Dictated Text`
3. **Get Dictionary from Input** -> `Contents of URL`
4. **Get Dictionary Value** -> key `reply`
5. **Speak Text** -> `Dictionary Value`
6. **Show Result** -> `Dictionary Value`

Rename to **Dispatch Assistant**. Shift-count questions (*"How many shifts today?"*, *"How many shifts tomorrow?"*, *"My shifts today"*) take the fast deterministic path; broader questions for authorized dispatch/office roles automatically route to AI Copilot.

---

## Step 2B: Android Setup (HTTP Shortcuts / MacroDroid)

### Option 1: HTTP Shortcuts (Free, Open-Source — Home Screen Widget & Quick Tile)

1. Install **HTTP Shortcuts** from Google Play or F-Droid.
2. Tap **`+`** -> **Regular HTTP Shortcut**.
3. Configure:
   - **Name**: `Today Shifts`
   - **Method**: `GET`
   - **URL**: `https://<your-api-host>/api/assistant/shifts/today` (or `?lang=fr`)
   - **Headers**: `Authorization` = `Bearer <your-token>`
4. Under **Response Handling**:
   - Display type: **Show Dialog** or **Show Toast**
   - Or under **Scripting -> Run on Success**, extract `reply` and speak it:
     ```javascript
     const data = JSON.parse(response.body);
     showDialog(data.reply, "Today's Shifts");
     ```
5. Long-press the shortcut -> **Place on Home Screen** (or add to Android Quick Settings Tile).

### Option 2: MacroDroid / Tasker (Hands-Free Voice + TTS)

1. Create a macro triggered by a **Home Screen Widget**, **Bluetooth Button**, or **Google Assistant Routine**.
2. Add Action **HTTP Request**:
   - `GET https://<your-api-host>/api/assistant/shifts/today` (or `POST /api/assistant/chat` with `{"text": "[voice_input]"}`)
   - Header: `Authorization: Bearer <your-token>`
   - Save response to a string variable and parse JSON key `reply`.
3. Add Action **Speak Text** using the extracted `reply` value.

---

## API Reference

| Endpoint | Method | Purpose | Response Key |
| --- | --- | --- | --- |
| `/api/assistant/shifts/today` | `GET` | Fast deterministic shift count & summary for today (`America/Toronto`). Optional `?lang=en\|fr`, `?scope=mine`. | `reply`, `summary` |
| `/api/assistant/shifts?date=YYYY-MM-DD` | `GET` | Fast deterministic shift summary for any date. | `reply`, `summary` |
| `/api/assistant/chat` | `POST` | Natural-language voice query (`{"text": "...", "lang": "en"}`). Fast-paths shift counts; delegates complex fleet queries to AI Copilot. | `reply`, `source` |

---

## Troubleshooting

| Issue | Likely Cause | Fix |
| --- | --- | --- |
| `401 Unauthorized` | Missing space after `Bearer` or expired token | Re-copy `Bearer <token>` from Web Settings -> Voice Assistant |
| `403 Forbidden` | Account deactivated or role lacks shift permissions | Verify employee active status and role in Web Console |
| Shortcut cannot read `reply` | Wrong HTTP method or URL typo | Ensure URL ends with `/api/assistant/shifts/today` (`GET`) or `/api/assistant/chat` (`POST`) |
