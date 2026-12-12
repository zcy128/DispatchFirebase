# School Bus Dispatch Platform & Mobile Fleet Suite

<p align="center">
  <strong>English</strong> |
  <strong><a href="README.fr.md">Français</a></strong> |
  <strong><a href="README.zh-CN.md">简体中文</a></strong>
</p>

---

A modern, full-stack open-source fleet dispatch, scheduling, and live tracking platform specifically tailored for **small-to-medium school bus fleet operators**.

### 🎯 Target Scale & Capacity
- **Daily Dispatch Shifts**: $< 2,000$ shifts / day
- **Fleet & Driver Roster**: $< 1,000$ staff members
- **Value Proposition**: Turnkey digital operations with near-zero idle infrastructure cost, automated serverless scaling, and rapid deployment.

---

## 🎬 Product Walkthrough Video

<p align="center">
  <img src="docs/media/intro-demo.gif" alt="School Bus Dispatch Platform — Morning Dispatch Storyline Demo" width="100%" />
</p>

<p align="center">
  <a href="docs/media/intro-demo.mp4"><strong>▶ Watch Full HD Video with Audio (1280×720 MP4)</strong></a>
</p>

### 🔄 Animated Time-Off & Shift Cover Workflow Demo (3 Scenarios)
*Live Driver App (`Company Office Chat`) ↔ Web Console (`Approver AI Agent`) walkthrough covering: (1) Named Substitute + Conflict Check (`Option B`), (2) `<= 2 Days` Auto-Broadcast Split (`AM`/`PM`), and (3) Manual Dispatch / HR Handling. Also available interactively inside the Web app via **Time Off Requests → Workflow Demo**.*

<p align="center">
  <img src="docs/media/timeoff-workflow-demo.gif" alt="Time-Off & Shift Cover Animated Workflow Demo (3 Scenarios)" width="100%" />
</p>

<details>
<summary><strong>📊 Time-Off Lifecycle State Machine (Mermaid Flowchart)</strong></summary>

```mermaid
flowchart TD
  Start(["Driver Submits Leave\n(Office Chat or Form)"]) --> Check["AI Detects Route & AM/PM Shifts\n+ Form Preview Confirmed"]
  Check --> Branch{"Substitute, Duration & Lead Time?"}

  Branch -- "Named Substitute\n(Conflict & CDL Checked)" --> PeerWait["awaiting_peer_confirm\n(Option B Peer Card Sent)"]
  PeerWait -- "Peer Taps Accept Cover\n(Pre-locks TemporaryAssignment)" --> PreApproved["pre_approved\nDeadline: min(now+24h, departure-2h)"]
  PeerWait -- "Peer Taps Decline (<= 2 Days)" --> Seeking
  PeerWait -- "Peer Taps Decline (> 2 Days)" --> ManualPending

  Branch -- "No Substitute & <= 2 Days\n& <= Far-Future Threshold (90d)" --> Seeking["seeking_coverage\n(Auto-Split AM / PM Slots)"]
  Seeking -- "0 Slots Filled" --> Unclaimed["Stage 2 Alert:\nBroadcasted · No Applicants"]
  Unclaimed --> ClaimSlot["Driver Claims Slot\n(Conflict & CDL Verified)"]
  Seeking --> ClaimSlot
  ClaimSlot -- "Partial Slots Filled (1/2)" --> Seeking
  ClaimSlot -- "All Slots Filled (> Auto-Cover Window)" --> PreApproved
  ClaimSlot -- "All Slots Filled (<= 14d Auto-Cover Window)" --> Approved

  Branch -- "> Far-Future Threshold (Default 90d / 3 mos)\nor > 2 Days Manual Review" --> ManualPending["pending\n(Requires HR Manual Approval)"]
  ManualPending -- "Enters Auto-Cover Window\n(Default <= 14d / 2 wks Prior)" --> Seeking
  ManualPending -- "Dispatcher Publishes Opening\nor Assigns Spare Driver" --> Assigned["Substitute Assigned\n(Ready for HR Decision)"]

  ManualPending -- "Approver Clicks Hold On" --> OnHold["on_hold (Paused)\nBlocks Auto-Cover & Auto-Approval"]
  Seeking -- "Approver Clicks Hold On" --> OnHold
  PreApproved -- "Approver Clicks Hold On" --> OnHold
  OnHold -- "Approver Clicks Release Hold" --> ManualPending

  PreApproved -- "No Intervention Before SLA\n(Auto-Finalize Sweep)" --> Approved["approved\n(Final Approved)"]
  PreApproved -- "Approver Clicks Approve\nin Approver AI Agent" --> Approved
  PreApproved -- "Approver Clicks Reject" --> Rejected["rejected"]
  Assigned -- "HR Approves" --> Approved
  Assigned -- "HR Rejects" --> Rejected
  ManualPending -- "HR Approves / Rejects" --> Approved

  Approved --> Trajectory["Appends [Work Trajectory] Audit Bubble\nin Web Agent & Notifies Driver Chat"]
  Rejected --> Trajectory
```

</details>

### 💳 Animated Expense Reimbursement & Policy Engine Demo (3 Scenarios)
*Live Driver App ↔ Web Expense & Policies Desk walkthrough covering: (1) Auto Pre-Approval with Configurable SLA, (2) Manual Review & Cap/Proof Gate, and (3) AI Policy Assistant (`Policies & Limits`). Also available interactively inside the Web app via **Expense Reimbursements → Workflow Demo**.*

<p align="center">
  <img src="docs/media/expense-workflow-demo.gif" alt="Expense Reimbursement & Policy Engine Animated Workflow Demo (3 Scenarios)" width="100%" />
</p>

<details>
<summary><strong>📊 Expense Reimbursement Lifecycle & Policy Engine (Mermaid Flowchart)</strong></summary>

```mermaid
flowchart TD
  Start(["Driver Submits Expense\n(Single Category + 1+ Receipts)"]) --> SingleCheck{"Single Category\n& Valid Amount?"}
  SingleCheck -- "Mixed Categories" --> RejectSubmit["400 Rejected\n(Enforce Single Category per Claim)"]
  SingleCheck -- "Valid" --> Eval["ExpensePolicyEvaluator\n(Shared Bi-Weekly Anchor, Monthly/Yearly Caps,\nReceipt & Completion-Proof Check)"]

  Eval --> AutoCheck{"autoPreApprove == true\n& Within Caps\n& Receipt Attached\n& No Proof Required?"}

  AutoCheck -- "Yes (e.g. Bus Washing, Washer Fluid)" --> PreApp["pre_approved\n(Isolated from Finance / Payroll)\nDeadline: now + Configurable SLA Days"]
  AutoCheck -- "No (e.g. Road Test / Over Cap)" --> Pending["pending\n(Default Tab: Pending Review\n+ Deterministic Warning Badges)"]

  PreApp -- "SLA Days Elapsed\n(No Hold / Intervention)" --> Approved["approved\n(Released to Bi-Weekly Payroll\n& QuickBooks Tax-Free Export)"]
  PreApp -- "Reviewer Clicks Approve" --> Approved
  PreApp -- "Reviewer Clicks Reject" --> Rejected["rejected"]

  Pending -- "HR / Fleet RBAC Review\n+ AI Pre-Check + Override Notes" --> Decision{"Reviewer Decision?"}
  Decision -- "Approve" --> Approved
  Decision -- "Reject" --> Rejected

  Policy["Policies & Limits + AI Copilot\n(Tune SLA Days or Update Caps via Confirmation Card)"] -. "Immutable Audit:\nexpense_policy_audit_logs" .-> Eval
```

</details>

---

## 🌐 Live Interactive Demo

A fully interactive public demo environment is available online with zero setup required:

| Application Module | Public Live URL | Access & Login Instructions |
| :--- | :--- | :--- |
| **Dispatch Office Console (`web`)** | [schoolbus.pcytech.ca](https://schoolbus.pcytech.ca/)<br>*(Mirror: [schoolbusdispatchapp.web.app](https://schoolbusdispatchapp.web.app/))* | On the sign-in screen, open **Demo Access** and click **Demo Admin** to enter the desktop console as the operations administrator.<br>*(Note: Navigate to `/?mode=ai` to directly open the full-screen standalone AI Copilot PWA)* |
| **Driver & Monitor App (`driver_app`)** | [schoolbus.pcytech.ca/driver](https://schoolbus.pcytech.ca/driver)<br>*(Mirror: [schoolbusdispatchapp.web.app/driver](https://schoolbusdispatchapp.web.app/driver))* | Click **"Quick Demo Credentials"** at the bottom of the login form to autofill demo credentials (`driver1d` / `Dispatch2026!`), choose your role as **Driver** or **Attendant**, and tap **Sign In** to experience the shift schedule, pre-trip inspections, and student boarding check-in. |
| **Parent Bus Tracker App (`parent_app`)** | [schoolbus.pcytech.ca/parent](https://schoolbus.pcytech.ca/parent)<br>*(Mirror: [schoolbusdispatchapp.web.app/parent](https://schoolbusdispatchapp.web.app/parent))* | Features passwordless passcode verification. Click **"Demo Phone"** or **"Demo Email"** to fill in demo credentials, tap **Continue**, then on the verification screen tap the amber **"Dev Passcode (Tap to autofill)"** banner to log in immediately and track the live school bus GPS route and arrival ETA. |
| **Model Context Protocol (MCP) Endpoint** | `https://dispatch-api-kv7qum3dca-nn.a.run.app/api/mcp` | Standard Anthropic MCP protocol server endpoint, allowing external AI clients (Claude Desktop, Cursor, Gemini CLI) to connect via MCP Token and inspect or run dispatch operations. |

---

## 📱 Application Suite & Core Feature Breakdown

The platform consists of a deeply integrated ecosystem of specialized applications serving fleet operators, field drivers, parents, and administrative staff:

### 1. Dispatch Office Management Console (`web`)
*Desktop & tablet operations console built with React, TypeScript, and Tailwind CSS for fleet dispatchers, supervisors, safety managers, and payroll accountants.*

- **Fleet Pulse Real-Time Operational Action Center & Customizable Layout**:
  - **Live Multi-User Sync**: Subscribes in real time via Firestore (`onSnapshot`) to today's dispatch gaps (Missing Driver, Missing Vehicle, Not Checked In), route crew/bus gaps, pending Time-Off approvals & cover gaps, open Student Incidents, Vehicle Defects, Hazard Reports, Expense Claims, and a tiered **Driver CDL Expiration Summary Watchlist** (`Expired`, `<= 7 Days`, `8–15 Days`, `16–30 Days`).
  - **Per-User Card Customization (Cross-Device DB Sync)**: Each user can enter **Customize Cards** mode to hide unneeded cards, reorder cards via drag-and-drop or step arrows, restore hidden cards, or reset to default; preferences are saved per user in Firestore (`user_preferences`) via `/api/dispatch/user-preferences/dashboard` for consistent layout across devices.
  - **Pinned Navigation**: **Fleet Pulse** is pinned at the top of the left sidebar across all operational domains, with a dedicated **Back to Fleet Pulse** action in Compliance Radar.
- **Interactive Shift Dispatch Board & Triage Workbench Mode**:
  - **3-Mode Dispatch Console (`Workbench` / `Card` / `Sheet`)**: Switch seamlessly between the split-pane **Workbench Mode** (default), virtualized **Card View**, and tabular **Sheet View** across morning (AM), midday (MD), and afternoon (PM) shifts.
  - **Top Category Cards & Status Filters**: Real-time health and issue categorization across `Total Shifts`, `On Track`, `Attention`, `Unassigned`, `Check-In Overdue`, `Stop Delayed`, and **`Alert Message`**.
  - **Left Issue Queue & Context-Aware Recommended Actions**: Left pane prioritizes shifts requiring intervention (`No Driver`, `No Vehicle`, `Late Check-In`, `Stop Delayed`, `Alert Message`). Selecting a shift automatically opens the tailored upper-right **Recommended Action** tool—deadhead-ranked and conflict-checked **Driver Assignment** list, safety-compliant **Vehicle Assignment** list, or inline **Parent Delay Alert & Driver Outreach** console—while the lower-right pane displays full **Shift Details, Crew/Vehicle Status, and Stop Arrival Timeline** with inline arrival timestamps and student boarding controls.
  - **Shift AI Copilot Command Window (Targeting Active Shift)**: Embedded directly at the top of the Shift Detail panel, with an active target badge (`Target: Route ...`). Enables dispatchers to execute instant natural-language dispatch commands:
    - *Driver Assignment*: `driver <name/id>` (e.g., `driver driver21` or `driver Alice`) fuzzy-matches roster by name, employee number, or numeric ID.
    - *Vehicle Assignment*: `vehicle <unit>` (e.g., `vehicle 1001` or `bus 2021`) strips unit prefixes and assigns verified fleet units.
    - *Student Passenger Boarding*: `pickup <student>`, `dropoff <student>`, and `absent <student>` (e.g., `pickup Benjamin`) updates stop manifests in real time.
    - *Crew Status & Check-In*: `checkin`, `attendant checkin`, and `checkout` trigger immediate punch records.
    - *Audit Log Feed*: Displays recent command execution history with color-coded status badges and fallback to Gemini AI for general shift queries.
  - **Two-Way SMS Driver & Attendant Outreach (Twilio Integration)**:
    - Dedicated `[SMS]` buttons on driver and attendant cards alongside internal chat and phone links.
    - Interactive conversation modal (`SmsConversationModal`) rendering today's bidirectional message timeline (outbound messages and incoming replies via Twilio webhooks).
    - 4 quick-response dispatch templates (*Check-In Reminder*, *Delay Notice*, *Urgent Callback*, *Pre-Trip Inspection*), 160-character segment counter, and Native SMS fallback.
  - **1-Click Vehicle Map Launcher**: Direct route and vehicle trajectory map button (`Navigation` icon) beside the assigned unit number.
  - **Automated Vehicle Delay Alert Messages (15 min & 45 min Thresholds)**: Configurable two-tier automatic parent SMS/Email delay notifications in **Reminder Settings**. Automatically dispatches the 1st alert when a vehicle runs **15 minutes** behind schedule and a 2nd escalation alert at **45 minutes** late, with idempotent tracking in `parentNotifications`.
- **Dynamic Crew & Substitute Driver Planning**: One-click driver and attendant substitution; pre-assign replacement drivers for approved time-off or emergency absences with zero schedule disruption.
- **Fleet & Vehicle Maintenance Center**: Full vehicle master registry (make, model, passenger capacity, wheelchair accessibility, VIN, odometer, fuel type). Tracks active status, maintenance history, and preventative service cycles.
- **Statutory 6-Month Inspection & SAAQ / CVOR Compliance**: Automated countdown for regulatory government safety inspections. Vehicles due or overdue for inspection or with critical defects are automatically blocked and excluded from the active dispatch assignment pool.
- **Driver & Attendant Compliance Roster**: Commercial Driver License (CDL class A/B/C/E/F), medical fitness renewal dates, and background checks with automated color-coded expiry warnings.
- **Routes, Runs & Student Manifests**: Visual route builder with ordered stop sequences, stop cloning (including assigned riders), stop-level operational day overrides (`runDays` subset-validated against the shift), alternating Odd/Even week parity (`weekParity`) for shared custody—honored by daily dispatch generation and 2-Opt route optimization—plus automated **Route Audit** diagnostics (empty stops, 1-click fix for missing school-stop students, shared-custody ignore flags, cross-shift duplicates, crew/vehicle time-overlap conflicts, inactive resource detection, and multi-route crew/vehicle quick filters) and **Student PDF Export** (profile on Page 1, stops itinerary on a dedicated Page 2+).
- **Charter Operations End-to-End Management**:
  - **Multi-Vehicle Fleet Coordination**: Supports large multi-bus charters (e.g., 10 buses) by decomposing a single trip into isolated crew shifts (driver + bus + attendant). Each crew independently records check-ins and stop arrivals while individual drivers see only their own assigned run.
  - **Searchable Crew Assignment**: Search and assign drivers and attendants dynamically with real-time license class, certification, and availability checks.
  - **1-Click Openings Publishing**: Publish unassigned charter shifts directly to Route Openings under a dedicated Charter category, enabling mobile self-service claiming by available drivers and attendants.
  - **4-Stop Round-Trip Itinerary Builder**: Standardized field-trip scheduling (#1 Morning Pickup at School @ 08:00 → #2 Dropoff at Destination @ 08:30 → #3 Afternoon Return Pickup @ 15:00 → #4 Dropoff at School @ 15:30), with interactive stop editing and real-time multi-platform synchronization.
  - **Transparent Compensation & Payroll Sync**: Configurable flat/hourly driver and attendant rates with EI insurable hours. Crew members view their verified compensation rate immediately upon mobile check-in, automatically queuing audited entries into the Payroll Workbench.
- **Payroll & Compensation Workbench + Bi-Weekly Payroll Suite**:
  - Flexible wage configuration (school board base rates, custom route/employee hourly and flat per-trip rates for drivers and attendants) with instant top-level memory and `localStorage` caching.
  - Auto-calculates daily shift earnings upon run completion, statutory holiday route assignment shift credits, and approved expense reimbursements with an immutable audit trail in `payroll_logs`.
  - **Driver Bi-Weekly Timesheet Details Modal & Vector PDF Statement**: Per-driver **Details** view breaking down 2-week wages, insurable EI hours, Week 1 vs. Week 2 subtotals, and every daily dispatch shift (`AM`/`PM`/`MIDDAY`/`CHARTER`), with 1-click **A4 PDF Statement** and **CSV** exports.
  - **QuickBooks & Canadian Payroll Export Integration**: Built-in exporter supporting **QuickBooks Online (QBO)** `TimeActivity` CSV, **QBO Bi-Weekly Summary** CSV, **QuickBooks Desktop Canada** native `.IIF` (`TIMEACT`) timesheet files, **Wagepoint / ADP / Ceridian Powerpay (Canada)** CRA/ROE batch CSV, and official Microsoft Excel (`.xlsx`) workbooks.
- **Expense Reimbursement Policy Engine & AI Policy Assistant**:
  - **Dynamic HR & Fleet Policies**: Configurable per-employee expense caps (bi-weekly pay period aligned with Bi-Weekly Payroll's shared anchor, monthly, yearly, or per-claim) with strict HR vs. Fleet group-level RBAC isolation and immutable `expense_policy_audit_logs`.
  - **Automated Pre-Approval & Configurable SLA**: Eligible standard claims (e.g. Bus Washing, Washer Fluid) automatically enter `pre_approved` (isolated from Finance/Payroll) and finalize to `approved` after a configurable calendar-day SLA (default 5 days, adjustable in **Policies & Limits**) unless held or rejected. The Expense Reimbursements page defaults to **Pending Review** and includes **Pre-Approved** in both summary cards and quick filters. Completion-proof items (e.g. Road Test, Class 4 Knowledge Test) always require manual review.
  - **Single-Category Claim Enforcement & AI Pre-Check**: Enforces one expense category per claim (supporting multiple receipts for that category), provides deterministic compliance badges, natural-language policy updates via AI Copilot confirmation cards, and on-demand AI receipt/soft-rule pre-checks.
- **Time-Off Approver AI Agent & 3-Day Coverage Pipeline**:
  - **Global Approver AI Agent Window**: Dedicated floating/dockable AI Agent window (left/right dock, maximize/minimize, unread badge & proactive toast alerts) visible globally to `admin` and `time_off` approvers. Driven by Firestore `onSnapshot` listeners (zero polling), it streams live employee submissions, substitute cover transitions (`Pre-Approved` with 24h / 2h-before-departure auto-finalize SLA), and persistent inline **Approve / Reject** work trajectory audit logs.
  - **3-Day Stage Tracker & Regions/Yards Coverage**: Dedicated lower tabs on the Time-Off Requests page tracking all 4 pipeline stages (`Submitted`, `Shift Cover`, `Pre-Approved`, `Final Approved`), flagging `Broadcasted · No Applicants` bottlenecks, and summarizing AM/PM shift coverage by Yard/Region.
- **Zero-Latency Global Caching & Virtualized Tables**: Top-level persistent state and IndexedDB/`localStorage` caching for Routes, Employees, Vehicles, Students, Schools, Yards, Payroll Rates, School Calendars, and Company Contacts, paired with `@tanstack/react-virtual` virtual scrolling across large operational tables.
- **Route Openings & Shift Bidding Workflow**: Dispatchers can publish open routes or temporary shifts to the driver pool. Review incoming driver bids, compare seniority or availability, and award shifts directly.
- **Safety, Defect & Incident Intake**: Immediate triage workflow for vehicle mechanical defects, roadside hazards, and student behavior incidents with photo evidence and resolution tracking.
- **BusPlanner Staging Route Sync**: Ingest, preview, and diff route data directly from BusPlanner staging collections, with automated scheduled activation or manual 1-click promotion to active live routes.
- **Dispatch Daily Payroll Operations Workbench (`dispatch_payroll`)**: Dedicated daily compensation review console connecting shift check-ins with payroll liability auditing. Features date navigation, real-time aggregate KPI cards (Total Pay, Insurable EI Hours, Needs Review, Synced to Finance), status filtering (`Approved`, `Pending Approval`, `Pending Checkout`, `Rejected`), multi-dimensional role/pay-option filtering, inline approval/rejection with reason auditing, and 1-click seamless navigation into the Payroll Department Finance Log.
- **Automated QA E2E Test Suite (`.agents/agents/qa-tester.md`)**: Built-in headless browser automation and test harness covering Charter Trips, Route Network, Staging Routes, and Dispatch Payroll modules with full CRUD validation, Console error auditing, and Network status verification.
- **External Telemetry & System Sync**: Unified settings management for BambooHR staff synchronization, Zonar GPS vehicle breadcrumb mapping, and BusPlanner integration.
- **Granular RBAC Security Matrix**: Fine-grained role-based access control protecting routes, HR records, wage information, and administrative settings across multiple operational roles.
- **Model Context Protocol (MCP) Token Management**: Generate, review, and revoke secure SHA-256 hashed API tokens for external AI agents connecting via the `/api/mcp` endpoint.

---

### 2. Driver & Monitor Mobile Hub (`driver_app`)
*Cross-platform mobile and Progressive Web App built with Flutter for school bus drivers and on-board attendants.*

- **Daily Shift Overview**: Real-time morning, midday, and afternoon shift timeline showing assigned run numbers, bus number, route description, and scheduled start times.
- **Bi-Weekly Timesheet & Payroll Breakdown**: Dedicated **Timesheet** tab synchronized in real time with the office Bi-Weekly Payroll Workbench. Displays 2-week total route wages, insurable EI hours, net payout (including approved expense reimbursements and statutory holiday credits), Week 1 vs. Week 2 comparisons, and a day-by-day dispatch shift list showing each shift's route, shift type (`AM`/`PM`/`MIDDAY`/`CHARTER`), check-in/out times, single-shift payroll amount, and single-shift EI hours.
- **One-Tap Shift Check-In / Check-Out**: Direct punch-in/punch-out syncs live arrival and departure status directly with the central dispatch shift board.
- **Assigned Charter Trips Module**: Dedicated charter cards showing assigned charter runs, client notes, crew roles (driver vs. attendant), and route stops. Cards render the 4-stop itinerary preview (#1 Pickup, #2 Dropoff, #3 Return Pickup, #4 Return Dropoff) with exact scheduled times. Includes one-tap Charter Check-In / Check-Out, instant disclosure of confirmed payroll rates (e.g., `$150.00 • 5.0h EI`), real-time stop arrival/departure timestamp logging, and automatic payroll linkage.
- **Turn-by-Turn Route Itinerary & Navigation**: Chronological list of bus stops with scheduled arrival times, student counts, and integrated interactive map navigation.
- **Student Boarding & Drop-Off Attendance**: Digital check-in for every student at their designated stop using quick-tap or camera/barcode scanning. Displays student alert tags (medical notices, authorized pickup persons).
- **Schedule 5 Pre-Trip Inspection Checklist**: Mandatory digital walk-around inspection complying with regulatory safety standards (MTO / SAAQ / CVOR). Requires odometer entry, fluid checks, emergency door tests, lighting checks, and mandatory defect sign-off prior to departure.
- **Defect & Hazard Reporting**: Immediate field reporting of mechanical defects (brakes, lights, tires, engine) or roadside hazards with descriptions and photo attachments, alerting dispatch in real-time.
- **Open Route Bidding**: In-app marketplace where drivers can browse posted route openings, view compensation rates, and submit shift bids directly from their mobile phone.
- **Real-Time Dispatch Team Chat & Company Office Concierge**: Secure two-way messaging channel with dispatchers and yard staff, plus an extensible bilingual (EN/FR) **Company Office Concierge** AI chat that checks assigned AM/PM routes, validates substitute driver conflicts & CDL compliance, renders interactive Time-Off preview & peer cover confirmation cards (`Accept Cover` / `Decline`), auto-broadcasts <=2-day uncovered leaves into separate AM/PM shift openings, and pushes live Pre-Approved / Approved status updates.
- **Push Notification Shift Reminders (FCM)**: Timely push notifications reminding drivers of upcoming shift departure times, pending pre-trip inspections, and dispatch updates.
- **Dynamic Expense Reimbursements**: Single-category expense submission (supporting multiple receipts per claim) synced live with office policy limits, displaying real-time cap warnings and `Pre-Approved (5-Day Review)` status tracking.

---

### 3. Parent Bus Tracker App (`parent_app`)
*Mobile-first Flutter application featuring Direction C (Family Bento) calming dark design, tailored for parents and legal guardians.*

- **Passwordless One-Time Passcode (OTP) Login**: Secure, frictionless sign-in using SMS mobile phone number or email address—no passwords to create or reset—with 1-tap demo credentials autofill.
- **Direction C Gentler Streak Family Bento Theme**: Calming obsidian (`#0B101D`) and warm school bus amber (`#FACC15`) palette with compact, non-intrusive cards preserving 74%+ screen space for live mapping.
- **3-Tab Navigation Architecture**:
  - **🏠 Bento**: Full-screen interactive map with real-time GPS telemetry, road polyline snapping, arrival ETA countdown slot (`< 2 MINS AWAY`), micro-stepper progress bar, direct driver call, and quick absence reporting.
  - **📅 Schedule**: Master weekly route plan vs. daily live dispatch view (e.g. Mon–Thu 3:00 PM standard vs. Friday 1:00 PM early dismissal), stop-by-stop itinerary, and live deviation indicators.
  - **📞 Support**: Dispatch Operations Desk with tabbed real-time live chat with dispatch, 24/7 SMS hotline guide with automated keywords, 1-tap emergency dialer, and multi-child switchable picker.
- **Parent-Centric Information Display**: Internal dispatcher route IDs (e.g. `OCDSB-001`) are omitted from the parent view to keep information clean and focused on bus unit numbers, driver names, and stop schedules.
- **Direct Student Absence Reporting**: Parents can report student absences in advance directly through the app, instantly notifying dispatch and removing the stop from the driver's active morning or afternoon pickup queue.
- **Multi-Student Family Support**: Parents with multiple enrolled children can seamlessly toggle between student profiles to track independent morning and afternoon bus runs.
- **Commute Lifecycle Status Badges**: Real-time visual status updates for student commute stages (`SCHEDULED`, `EN_ROUTE`, `APPROACHING`, `BOARDED`, `DROPPED_OFF`, `ABSENT`).
- **Customizable Commute Alerts**: Configurable push, SMS, and email alerts for when the bus is approaching the stop (e.g. 5 minutes away), safe boarding confirmation, and safe drop-off delivery.

---

### 4. AI Fleet Copilot & MCP Standard Server
*Voice-enabled intelligent operations assistant and standard agent connectivity layer.*

- **Hands-Free Walkie-Talkie Voice Interface**: Native speech-to-text dictation and high-fidelity text-to-speech audio readout for effortless voice operations.
- **Dual-Engine Architecture**:
  - *Zero-Cost Built-in Semantic Engine*: $0 token cost; instant regex and Firestore query execution for shift coverage lookups, vacant route queries, vehicle status checks, and payroll summaries.
  - *Generative Gemini LLM Engine*: Seamless escalation for complex reasoning, schedule optimization queries, and cross-domain operational questions.
- **Interactive ActionCards**: Chat interface dynamically generates clickable cards for instant driver reassignment, route status summaries, vehicle inspection details, and incident intake.
- **Standard Anthropic Model Context Protocol (MCP)**: Native `/api/mcp` endpoint and local stdio server enabling external AI tools (Claude Desktop, Cursor, Gemini CLI, custom agents) to securely inspect schedules, query driver compliance, and trigger dispatch assignments.

---

### 5. High-Performance Go Backend Microservice (`server`)
*Enterprise-grade Go microservice deployed on Google Cloud Run with sub-second response times and serverless scaling.*

- **Clean & CQRS Architecture**: High-concurrency REST API using Go 1.24+ and the Chi router, optimized for high-throughput mobile telemetry and web socket streaming.
- **Zero-Login Frictionless Email Workflows**: Twilio SendGrid / Amazon SES webhook integration allowing drivers to request time off via email and managers to approve directly from their corporate email inbox with 1-click signed URLs.
- **Twilio SMS Gateway & Two-Way Messaging Pipeline**: Automated SMS dispatch for parent passwordless authentication codes, operational route alerts, and two-way crew SMS conversation API (`POST /api/sms/send`, `GET /api/sms/history`) with Twilio webhook ingestion (`POST /api/integrations/twilio/sms-inbound`), phone normalizer, and dev simulation fallback.
- **API Version & Health Inspection**: Public `/api/version` and `/health` endpoints reporting live server version (`v1.0.8`), operational mode, and timestamp.
- **External Integration Pipeline**: Robust background sync engine interfacing with BambooHR (HR directory), Zonar Systems (GPS vehicle breadcrumbs and idle detection), and BusPlanner (staging route schedules).
- **Google BigQuery Cold Archiving**: Automated scheduled data pipeline that archives completed dispatch records, driver logs, and student attendance to BigQuery for regulatory compliance, long-term auditing, and analytics.

---

## 🌟 Key Advantages & Feature Highlights

### 1. Ultra-Low Operating Cost (Serverless Cloud Architecture)
- Built entirely on **Firebase + Google Cloud Run** with true pay-as-you-go economics.
- Services scale to zero automatically during non-peak operating windows, keeping monthly cloud overhead extraordinarily low for independent and regional bus contractors.

### 2. Comprehensive End-to-End Fleet Suite
- **Daily Dispatch Console**: Morning, midday, and afternoon shift management with real-time driver attendance and route assignment tracking.
- **Route & Student Records**: Integrated bus stop geofencing, student manifests, home-to-school address mappings.
- **Driver & Vehicle Compliance**: Commercial Driver License (CDL) expiration warnings, vehicle technical specifications, and active status.
- **Pay Rates & Daily Payroll**: Custom hourly and flat per-trip wage rates, instant calculation of verified payroll hours upon shift completion.
- **Incident & Safety Intake**: Immediate intake and audit lifecycle for vehicle defects, roadside hazards, and student misconduct reports.

### 3. Full Real-Time Synchronization Across All Views
- Deeply reactive architecture powered by Firebase Firestore listeners and WebSockets.
- From bus stop arrivals to leave requests, student incidents, and the dispatch shift board: **all pages update in real-time with zero manual page refreshes**.

### 4. Zero-Login Multi-Channel Email Workflows
- **Frictionless Employee Leave Requests**: Drivers and monitors can request time off by simply sending an email from their verified email address without logging into the app.
- **1-Click HR Email Approvals**: HR managers and dispatch supervisors can approve or reject leave requests directly from notification emails in their corporate inbox with a single click—no portal login required.

### 5. Automated Mobile Push Reminders (Firebase Cloud Messaging)
- Automated push notifications to drivers' mobile devices: clock-in reminders before shift start, mandatory pre-trip vehicle inspection alerts, and real-time dispatch schedule changes.

### 6. Advance Substitute & Cover Driver Scheduling
- When an employee's time-off request is approved in advance, dispatchers can immediately assign substitute/cover drivers on the workbench calendar, eliminating morning-of staffing crises.

### 7. Fleet Maintenance & Statutory Inspection Tracking
- **Government-Mandated 6-Month Safety Inspections**: Automated countdown and alerts for regulatory biannual and annual safety inspections.
- **Routine Maintenance Cycles**: Tracks oil changes, brake wear, and mechanical repairs, automatically taking buses out of the active dispatch pool when undergoing service.

### 8. Built-in Real-Time Team Chat
- Secure operational instant messaging between dispatchers, yard supervisors, and fleet personnel for instant traffic and emergency communications.

### 9. Dual-Engine AI Copilot & Full Voice I/O
- **Dual-Engine Architecture**:
  - **Zero-Cost Built-in Semantic Engine**: Free, instantaneous regex/pattern execution against Firestore for high-frequency queries (shift coverage overview, vacant routes, vehicle fleet status, student safety incidents, HR directory, time off requests, payroll, expense claims) with 0 token consumption.
  - **Generative Gemini Fallback**: Seamless escalation to Gemini API for complex inquiries, long-tail operations, and cross-domain reasoning, complete with per-user token quotas and rate limiting.
- **Interactive ActionCards**: UI dynamically renders structured, clickable action cards directly in chat (shift assignment overview, assign driver confirmation, vehicle details, student incident reports, payroll tiers, expense claims).
- **Multi-Language Voice I/O**:
  - Real-time speech-to-text dictation input via Web Speech API (English, Chinese, French).
  - High-quality text-to-speech (TTS) auto-readout for hands-free voice operations on the go.
- **Mobile PWA Standalone Mode**:
  - Installable directly as a standalone desktop/mobile Progressive Web App.
  - Access `/?mode=ai` for a clean, full-screen walkie-talkie style voice dispatch assistant.
- **iOS Siri Shortcuts & Android Voice Assistant**:
  - Dedicated `/api/assistant/shifts/today` (zero-AI fast path) and `/api/assistant/chat` endpoints authenticated via Personal Access Tokens generated in **Settings → Voice Assistant**.
  - Strict role-based scoping: dispatchers and office roles receive fleet-wide shift counts and status summaries, while drivers and attendants only hear their own assigned shifts.

### 10. Anthropic Model Context Protocol (MCP) Standard Integration
- **Native MCP Standard Support**: Built-in standardized MCP Server supporting both local Stdio transport (`server/cmd/mcp`) and remote HTTP MCP endpoint (`/api/mcp`).
- **External AI Agent Connectivity**: External AI tools (such as Claude Desktop, Cursor, Gemini CLI, or custom autonomous agents) can securely inspect live dispatch shifts, check vacant routes, verify driver/vehicle compliance, and trigger driver assignments.
- **Secure Token Management**: Operators can generate dedicated MCP Tokens with custom expirations in the **Settings** view, protected by SHA-256 hash storage and scoped to the user's RBAC role.

### 11. Granular RBAC & Zero-Overhead Row-Level Security
- **Ultra-Lean Claims Architecture (`Role + Overrides`)**: Manages 34 granular operational modules across 12 roles. To comply strictly with Firebase Auth's 1,000-byte token claim ceiling, Custom Claims only store the employee's base role and delta diffs (`ovr`), keeping token payloads ultra-compact (< 50 bytes) with zero redundant database queries.
- **Production Row-Level Security Rules**: Firestore security rules (`firestore.rules`) enforce in-memory ownership checks:
  - **Operational Forms Isolation**: Drivers and attendants can only query and submit their own time-off requests, defect reports, student incident reports, roadside hazard notices, vehicle sign-outs, and expense reimbursements.
  - **Assigned Route & Shift Scoping**: Field crews only read route manifests, student passenger alerts, and dispatch shifts assigned to their employee ID (`resource.data.assignedEmployeeIds`).
  - **High-Security Financial & Staging Isolation**: Dispatch payroll approvals are reserved for dispatchers and audited by payroll accountants; credentials, secrets, and raw staging collections reject all direct client requests.

### 12. BigQuery Cold Archiving & Disaster Recovery
- Active operational records reside in Firestore for sub-second latency and real-time streaming.
- Completed shifts, audit trails, and attendance logs are archived to Google BigQuery, ensuring long-term audit compliance, data security, and analytics without bloating database costs.

### 13. BusPlanner Staging Routes
- **Staging Routes** lists shifts, stops, and students pulled from BusPlanner. The page does not assign drivers, vehicles, or attendants.
- A dispatcher with write access can copy one staging route into the live route. Existing crew assignments stay as they are.
- Automatic copy runs only after BusPlanner sync is turned on. Each shift is applied at 9:00 AM America/Toronto on the weekday before its effective date. If that day is a weekend, the copy moves to Friday at 9:00 AM. The previous shift keeps running through the weekend and retires on the calendar day before the effective date.
- While sync is off, demo mode recreates five sample staging routes every Monday at 9:00 AM. Those samples are not copied into live routes automatically. The default BusPlanner address is `https://school.mybusplanner.ca`.

### 14. External Sync and Zonar Vehicle Trace
- **External Data Sync** holds BambooHR, Zonar, and BusPlanner settings. Passwords and API keys stay on the server and are never returned to the browser.
- BambooHR sync reads employees only. Zonar GPS polling and Zonar route write-back are separate switches. Route data is prepared locally and is not posted to Zonar until route sync is turned on.
- On a dispatch stop, the map can draw that vehicle's Zonar path and idle stops for the shift day when Zonar sync is enabled.

---

## Core Architecture & Tech Stack

| Module | Technologies | Description |
| :--- | :--- | :--- |
| **Driver Mobile & Web App (`driver_app`)** | **Flutter (Android / iOS / Web)** | Shift scheduling, clock-in/out, Pre-trip inspections, student boarding & drop-off check-in via barcode/camera scan, real-time dispatch alerts |
| **Parent Mobile & Web App (`parent_app`)** | **Flutter (Android / iOS / Web)** | Passwordless one-time passcode login, live school bus GPS tracking on OpenStreetMap, accurate arrival ETA, student absence reporting |
| **Dispatch Office Web Console (`web`)** | **React + TypeScript + Vite + Tailwind CSS** | High-density operations dashboard, route scheduling, BusPlanner staging, temporary driver/bus substitution, vehicle and driver compliance roster, voice AI Copilot (PWA ready) |
| **Backend API Service (`server`)** | **Go (Golang 1.24+) + Chi Router** | High-performance microservices (CQRS architecture, Twilio SMS gateway, BusPlanner staging, Zonar GPS, ETA route calculation, dual-engine AI Copilot) |
| **MCP Standard Server (`server/cmd/mcp`)** | **Go + Anthropic MCP SDK** | Standard Model Context Protocol server enabling external Claude Desktop / Cursor / custom AI agents to safely execute dispatch queries and operations |
| **Cloud Data & Event Streaming** | **Firebase / Firestore / Cloud Storage / Cloud Run** | Real-time push notifications, distributed event-driven state synchronization, scale-to-zero serverless hosting |
| **Analytics & Cold Storage** | **Google BigQuery** | Long-term compliant shift archiving and historical reporting |

---

## Monorepo Directory Structure

```text
DispatchFirebase/
├── driver_app/                          # Flutter app for school & charter bus drivers and monitors
│   ├── lib/
│   │   ├── core/                        # Network, auth interceptors & storage fallback
│   │   ├── features/                    # Dispatch, timesheet, charter, chat, pretrip, route, auth
│   │   └── firebase_options.dart.example# Firebase client configuration template
│   ├── test/                            # Comprehensive P0-P2 unit test suites (49+ tests)
│   ├── TESTING.md                       # Unit testing instructions (EN / FR / ZH)
│   └── web/firebase-messaging-sw.js.example # Web Push notification ServiceWorker template
├── parent_app/                          # Flutter app for parents (live bus tracker & arrival alerts)
│   ├── lib/                             # Map layers, BLoC state machine, bento cards & sheets
│   ├── test/                            # Comprehensive P0-P2 unit & widget test suites (51 tests)
│   └── TESTING.md                       # Parent app testing guide (EN / FR / ZH)
├── web/                                 # React + Vite fleet operations desktop console
│   ├── .env.example                     # Web console environment variables template
│   └── src/                             # Fleet dashboard, views, components, AI Copilot & store
├── server/                              # Go backend microservice
│   ├── cmd/server/main.go               # Web API server entrypoint
│   ├── cmd/mcp/main.go                  # Anthropic MCP Server entrypoint
│   ├── cmd/seed/main.go                 # Initial master data and mock seeding CLI
│   └── internal/                        # Auth, repository layer, ETA, email/SMS services, AI engine & MCP handler
├── docs/                                # Technical specifications, testing guides (testing-guide.md) & manuals
├── deploy/                              # Google Cloud Run deployment scripts & Docker configurations
├── scripts/                             # Automated version bumping and CI release automation scripts
├── pcyweb/                              # Partner & carrier public web portal
├── design-demos/                        # UI/UX interactive prototypes and mockups
├── .env.example                         # Root environment variables template
├── firestore.rules                      # Firestore database security rules
├── README.md                            # English documentation (Primary)
├── README.fr.md                         # Documentation en français
└── README.zh-CN.md                      # 中文使用说明
```

---

## Getting Started & Local Setup Guide

All production credentials and sensitive keys have been decoupled from the public codebase. Follow the steps below to configure your development environment.

### 1. Backend Server Setup (`server`)

1. Copy the environment configuration template:
   ```bash
   cp .env.example .env
   ```
2. Open `.env` and fill in your desired settings (default values work out-of-the-box for local testing).
3. Start the Go API server:
   ```bash
   cd server
   go run ./cmd/server
   ```
   The backend API will be available on `http://localhost:8080`.
4. *(Optional)* Run the local standalone MCP server:
   ```bash
   cd server
   go run ./cmd/mcp
   ```

---

### 2. Driver App Setup (`driver_app`)

1. Configure Firebase:
   - **Method A (Recommended)**: Run `flutterfire configure` in the `driver_app` root directory to link your own Firebase project.
   - **Method B**: Copy template files and populate your project keys:
     ```bash
     cd driver_app
     cp lib/firebase_options.dart.example lib/firebase_options.dart
     cp web/firebase-messaging-sw.js.example web/firebase-messaging-sw.js
     ```
2. Install dependencies and run the application:
   ```bash
   flutter pub get
   flutter run -d chrome  # or target an Android / iOS device/emulator
   ```

---

### 3. Parent App Setup (`parent_app`)

The Parent App connects directly to the Go Backend API without requiring direct Firebase SDK configuration:

```bash
cd parent_app
flutter pub get

# Run in local development mode (defaults to http://localhost:8080)
flutter run -d chrome

# Build for production with custom backend URL
flutter build web --dart-define=API_BASE_URL=https://your-api-domain.com
```

---

### 4. Dispatch Office Web Console (`web`)

1. Configure client environment:
   ```bash
   cd web
   cp .env.example .env.local
   ```
2. Install dependencies and launch the Vite dev server:
   ```bash
   npm install
   npm run dev
   ```
   Open your browser at `http://localhost:3000`.

---

## Security & Open Source Guidelines

- **Credential Hygiene**: **Never** commit files containing actual private keys or secrets (`serviceAccountKey.json`, `firebase_options.dart`, `.env`). All such files are strictly excluded via `.gitignore`.
- **Zero-Backdoor API Authentication**: The Go backend microservice strictly enforces HMAC-SHA256 signed MCP tokens (`dsp_mcp_...`) or verified Firebase ID tokens across all protected endpoints. Static and mock tokens (`mock-token-*`, `mock-admin-token-*`) are completely abolished. Deactivated accounts (`is_active = false`) are immediately rejected with `403 Forbidden` across all endpoints.
- **Client Session Isolation & Safe Offline Fallback**: The Flutter driver app automatically injects authenticated Bearer tokens via `AuthenticatedHttpClient` while stripping any mock tokens. Offline fallback is strictly confined to genuine network/transport outages (`transportFailed == true`); active server rejections (HTTP 401/403) immediately block login. Existing genuine tokens (Firebase JWT or HMAC MCP) are strictly preserved across offline sessions. Canonical driver demo credentials align to `EMP-2001` (David Miller) to ensure push notification token registration (`/api/public/devices/register`) complies with strict identity matching.
- **Public API Guard & Rate Limiting**: Shift details, device registrations, vehicle sign-outs, and inspection uploads require authenticated sessions. Anonymous access is strictly limited to public read-only catalogs (schools, yards, basic vehicle info) defended by IP rate limiting with spoofing protection.
- **Firestore Security Rules**: Production-grade security rules (`firestore.rules`) enforce granular module-level overrides, role inheritance, and row-level document ownership checks entirely in memory with 0 extra billing reads.
- **Client Query Scoping**: All mobile and web clients query collections with scoped filters (e.g. `where('employeeId', '==', id)`), ensuring Firestore rules can validate operations without permission denial or over-fetching.
- **Integration secrets**: BusPlanner, Zonar, and BambooHR credentials, and the BusPlanner staging collections, are readable only by the API. Firestore rules deny browser access.
- **MCP Token Security**: MCP Tokens are hashed with SHA-256 before storing in Firestore. The raw token is only returned to the administrator once upon creation.

---

## 🛠️ Operations & Data Lifecycle Guides

- 🧪 **[Monorepo Master Testing Guide & Browser QA Agent](docs/testing-guide.md#english)** ([Français](docs/testing-guide.md#français) | [简体中文](docs/testing-guide.md#简体中文)):
  - **Single Source of Truth** for testing across the entire monorepo: Web console (104 Vitest tests across 18 test suites), Driver mobile app (49 Flutter tests), Parent tracker app (51 Flutter tests), and autonomous browser E2E QA testing ([`.agents/agents/qa-tester.md`](.agents/agents/qa-tester.md)).
  - Direct links to subsystem test guides: [Web Unit Tests](docs/unit-test-instructions.md), [Driver App Testing](driver_app/TESTING.md), and [Parent App Testing](parent_app/TESTING.md).
- 📘 **[Firestore TTL & Cloud Scheduler Archiving Guide](docs/firestore-ttl-cloud-scheduler-instructions.md#english)** ([Français](docs/firestore-ttl-cloud-scheduler-instructions.md#français) | [简体中文](docs/firestore-ttl-cloud-scheduler-instructions.md#简体中文)):
  - Instructions for configuring Firestore Time-to-Live (TTL) in Google Cloud Console.
  - Setting up the single unified Cloud Scheduler job (`/api/admin/archive/sync-all`) to archive shifts, logs, and time-off requests to BigQuery with minimal cloud cost.
  - Transparent dual-engine query fallback between Firestore hot storage and BigQuery cold storage.
- 🤖 **[Local AI Model Setup Guide (Ollama + Qwen 3.5 2B)](docs/local-ai-ollama-setup-guide.md#english)** ([Français](docs/local-ai-ollama-setup-guide.md#français) | [简体中文](docs/local-ai-ollama-setup-guide.md#简体中文)):
  - Step-by-step installation on Linux / Oracle Cloud Always Free ARM VMs (`zstd`, Ollama, `qwen3.5:2b` with `think: false`), SSH tunnel forwarding for local dev, and one-click verification from **System Settings → Test AI Connection**.
- 🎙️ **[Voice Assistant Setup Guide (iOS Siri & Android)](docs/voice-assistant-setup-guide.md)** ([Français](docs/voice-assistant-setup-guide.fr.md) | [简体中文](docs/voice-assistant-setup-guide.zh-CN.md)):
  - Configure iOS Siri Shortcuts and Android HTTP Shortcuts / MacroDroid to query today's shifts hands-free using Personal Access Tokens from **Settings → Voice Assistant**, with strict RBAC scoping between fleet staff and crew.
- 📄 **[Fleet Operations Manual (PDF)](docs/operations-manual-en.pdf)** ([Word](docs/operations-manual-en.docx) | [Français PDF](docs/operations-manual-fr.pdf) | [中文 PDF](docs/operations-manual-zh.pdf)): Complete day-to-day operations guide for dispatchers, safety managers, and fleet supervisors.

---

## License

This project is licensed under the [MIT License](LICENSE).
