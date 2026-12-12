export interface AIActionCard {
  type: 'unassigned_shifts' | 'confirm_action' | 'action_success' | 'action_cancelled' | string;
  title: string;
  actionId?: string;
  requiresAck?: boolean;
  data?: any;
}

export interface AIChatRequest {
  message: string;
  date: string;
  yardFilter?: string;
  operatorId?: string;
  operatorName?: string;
  userRole?: string;
  pagePermissions?: Record<string, string>;
  activePage?: string;
  pageContext?: Record<string, string>;
  actionId?: string;
  confirmed?: boolean;
  confirmActionId?: string;
  confirmAccepted?: boolean;
  lang?: string;
}

export interface AIChatResponse {
  reply: string;
  actionCards?: AIActionCard[];
  suggestedQuestions?: string[];
  engine?: string;
  quotaUsed?: number;
  quotaLimit?: number;
  quotaRemaining?: number;
  quotaExhausted?: boolean;
}

export interface AIChatMessage {
  id: string;
  sender: 'user' | 'assistant';
  text: string;
  timestamp: string;
  cards?: AIActionCard[];
  suggestedQuestions?: string[];
  engine?: string;
  isPending?: boolean;
}

export interface AICopilotStatus {
  status: string;
  engine: string;
  hasApiKey: boolean;
  ollamaConfigured?: boolean;
  ollamaModel?: string;
  name: string;
  supported: string[];
  version: string;
  quotaUsed?: number;
  quotaLimit?: number;
  quotaRemaining?: number;
  quotaExhausted?: boolean;
}

export interface AITestResult {
  ok: boolean;
  engine: string;
  model?: string;
  latencyMs: number;
  reply?: string;
  error?: string;
  geminiConfigured?: boolean;
  ollamaConfigured?: boolean;
  promptTokens?: number;
  promptEvalRate?: number;
  evalTokens?: number;
  evalRate?: number;
  loadDurationMs?: number;
}

export interface MCPTokenResponse {
  token: string;
  expiresAt: string;
  ttlDays: number;
  serverUrl: string;
  mcpHttpUrl: string;
  user: {
    uid: string;
    email: string;
    username?: string;
    fullName?: string;
    role: string;
    employeeId: string;
    pagePermissions?: Record<string, string>;
  };
}

export interface AssistantShiftItem {
  id: string;
  routeNo: string;
  shiftType: string;
  firstStopTime?: string;
  unitNumber?: string;
  roleOnShift: string;
  checkedIn: boolean;
  health?: string;
}

export interface AssistantShiftSummary {
  date: string;
  scope: 'fleet' | 'personal';
  role: string;
  total: number;
  amCount: number;
  middayCount: number;
  pmCount: number;
  otherCount?: number;
  unassignedCount?: number;
  checkedInCount: number;
  redCount?: number;
  yellowCount?: number;
  greenCount?: number;
  shifts?: AssistantShiftItem[];
}

export interface AssistantVoiceResponse {
  reply: string;
  summary?: AssistantShiftSummary;
  source: 'direct' | 'ai';
  lang: string;
  date: string;
}
