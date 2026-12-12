import { memo, useCallback, useEffect, useState } from 'react';
import {
  AlertTriangle,
  Bot,
  CheckCircle2,
  FileCheck2,
  Loader2,
  Plus,
  ShieldAlert,
  Sparkles,
  Trash2,
} from 'lucide-react';
import { TimeOffService } from '../../services/timeOffService';
import { LeavePolicy, LeavePolicyAuditLog, LeavePolicyJudgment } from '../../types/timeOff';

interface LeavePoliciesTabProps {
  canEdit: boolean;
}

const EMPTY_DRAFT: Partial<LeavePolicy> = {
  policyName: '',
  startDate: '',
  endDate: '',
  applyToRole: 'ALL',
  rulePrompt: '',
  actionOnDefault: 'BLOCK_OR_ESCALATE',
  requireProof: true,
  priority: 10,
  enabled: true,
};

export const LeavePoliciesTab = memo(function LeavePoliciesTab({ canEdit }: LeavePoliciesTabProps) {
  const [policies, setPolicies] = useState<LeavePolicy[]>([]);
  const [auditLogs, setAuditLogs] = useState<LeavePolicyAuditLog[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [draft, setDraft] = useState<Partial<LeavePolicy>>(EMPTY_DRAFT);

  // Dry-run AI Policy Judge sandbox
  const [sampleReason, setSampleReason] = useState('root canal at dentist');
  const [testingJudge, setTestingJudge] = useState(false);
  const [judgeResult, setJudgeResult] = useState<LeavePolicyJudgment | null>(null);

  const loadData = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [polRows, logRows] = await Promise.all([
        TimeOffService.listLeavePolicies(),
        TimeOffService.listLeavePolicyAuditLogs().catch(() => []),
      ]);
      setPolicies(
        [...polRows].sort((a, b) => (b.priority || 0) - (a.priority || 0))
      );
      setAuditLogs(logRows);
    } catch (err: any) {
      setError(err?.message || 'Failed to load leave policies');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadData();
  }, [loadData]);

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!canEdit) return;
    setSaving(true);
    setError(null);
    try {
      await TimeOffService.saveLeavePolicy({
        ...draft,
        endDate: draft.endDate || draft.startDate,
      });
      setDraft(EMPTY_DRAFT);
      await loadData();
    } catch (err: any) {
      setError(err?.message || 'Failed to save leave policy');
    } finally {
      setSaving(false);
    }
  };

  const handleToggleEnabled = async (policy: LeavePolicy) => {
    if (!canEdit) return;
    try {
      await TimeOffService.saveLeavePolicy({ ...policy, enabled: !policy.enabled });
      await loadData();
    } catch (err: any) {
      setError(err?.message || 'Failed to update policy status');
    }
  };

  const handleDelete = async (id: string) => {
    if (!canEdit) return;
    try {
      await TimeOffService.deleteLeavePolicy(id);
      if (draft.id === id) setDraft(EMPTY_DRAFT);
      await loadData();
    } catch (err: any) {
      setError(err?.message || 'Failed to delete policy');
    }
  };

  const handleTestJudge = async () => {
    if (!draft.rulePrompt?.trim()) {
      setError('Enter a Rule Prompt first to test the AI Policy Judge.');
      return;
    }
    setTestingJudge(true);
    setError(null);
    try {
      const res = await TimeOffService.testLeavePolicyJudge(draft, sampleReason);
      setJudgeResult(res);
    } catch (err: any) {
      setError(err?.message || 'AI Policy Judge dry-run failed');
    } finally {
      setTestingJudge(false);
    }
  };

  return (
    <div className="space-y-6">
      {error ? (
        <div className="rounded-xl border border-rose-500/30 bg-rose-950/40 px-4 py-3 text-xs text-rose-200 flex items-center gap-2">
          <AlertTriangle className="w-4 h-4 text-rose-400 shrink-0" />
          <span>{error}</span>
        </div>
      ) : null}

      <div className="grid grid-cols-1 lg:grid-cols-12 gap-6">
        {/* Left: Policy Editor + AI Judge Sandbox */}
        <div className="lg:col-span-5 bg-slate-900 border border-slate-800 rounded-2xl p-5 space-y-4">
          <div className="flex items-center justify-between border-b border-slate-800 pb-3">
            <div className="flex items-center gap-2">
              <Sparkles className="w-4 h-4 text-amber-400" />
              <h3 className="text-sm font-bold text-white">
                {draft.id ? 'Edit Dynamic Leave Policy' : 'New Dynamic Leave Policy'}
              </h3>
            </div>
            {draft.id ? (
              <button
                type="button"
                onClick={() => setDraft(EMPTY_DRAFT)}
                className="text-xs text-slate-400 hover:text-white cursor-pointer"
              >
                Cancel Edit
              </button>
            ) : null}
          </div>

          <form onSubmit={handleSave} className="space-y-3 text-xs">
            <div>
              <label className="block text-slate-400 mb-1 font-medium">Policy Name</label>
              <input
                type="text"
                required
                value={draft.policyName || ''}
                onChange={(e) => setDraft({ ...draft, policyName: e.target.value })}
                placeholder="e.g. Feb 2026 Staffing Shortage Restriction"
                className="w-full rounded-lg bg-slate-950 border border-slate-700 px-3 py-2 text-slate-100 focus:border-amber-400 focus:outline-none"
              />
            </div>

            <div className="grid grid-cols-2 gap-3">
              <div>
                <label className="block text-slate-400 mb-1 font-medium">Start Date</label>
                <input
                  type="date"
                  required
                  value={draft.startDate || ''}
                  onChange={(e) => setDraft({ ...draft, startDate: e.target.value })}
                  className="w-full rounded-lg bg-slate-950 border border-slate-700 px-3 py-2 text-slate-100 focus:border-amber-400 focus:outline-none"
                />
              </div>
              <div>
                <label className="block text-slate-400 mb-1 font-medium">End Date</label>
                <input
                  type="date"
                  value={draft.endDate || ''}
                  onChange={(e) => setDraft({ ...draft, endDate: e.target.value })}
                  className="w-full rounded-lg bg-slate-950 border border-slate-700 px-3 py-2 text-slate-100 focus:border-amber-400 focus:outline-none"
                />
              </div>
            </div>

            <div className="grid grid-cols-2 gap-3">
              <div>
                <label className="block text-slate-400 mb-1 font-medium">Apply To Role</label>
                <select
                  value={draft.applyToRole || 'ALL'}
                  onChange={(e) => setDraft({ ...draft, applyToRole: e.target.value })}
                  className="w-full rounded-lg bg-slate-950 border border-slate-700 px-3 py-2 text-slate-100 focus:border-amber-400 focus:outline-none"
                >
                  <option value="ALL">ALL Staff</option>
                  <option value="FixedRouteDriver">Fixed Route Driver</option>
                  <option value="SpareDriver">Spare Driver</option>
                  <option value="Attendant">Attendant</option>
                  <option value="Office">Office / Dispatch</option>
                </select>
              </div>
              <div>
                <label className="block text-slate-400 mb-1 font-medium">Priority (Higher Wins)</label>
                <input
                  type="number"
                  min={1}
                  max={100}
                  value={draft.priority ?? 10}
                  onChange={(e) => setDraft({ ...draft, priority: Number(e.target.value) || 10 })}
                  className="w-full rounded-lg bg-slate-950 border border-slate-700 px-3 py-2 text-slate-100 focus:border-amber-400 focus:outline-none"
                />
              </div>
            </div>

            <div>
              <label className="block text-slate-400 mb-1 font-medium">
                Plain-Language Policy &amp; Exemptions (AI Judge Prompt)
              </label>
              <textarea
                rows={4}
                required
                value={draft.rulePrompt || ''}
                onChange={(e) => setDraft({ ...draft, rulePrompt: e.target.value })}
                placeholder="e.g. Severe staffing shortage in February. No leave allowed except Jury Duty, doctor/dentist appointments, medical emergencies, or bereavement. Vacations and personal trips are not permitted."
                className="w-full rounded-lg bg-slate-950 border border-slate-700 px-3 py-2 text-slate-100 focus:border-amber-400 focus:outline-none"
              />
            </div>

            <div className="flex flex-wrap items-center justify-between gap-3 pt-1">
              <label className="inline-flex items-center gap-2 text-slate-300 cursor-pointer">
                <input
                  type="checkbox"
                  checked={!!draft.requireProof}
                  onChange={(e) => setDraft({ ...draft, requireProof: e.target.checked })}
                  className="rounded border-slate-600 bg-slate-950 text-amber-500"
                />
                <span>Require Proof (24h Auto-Request)</span>
              </label>

              <label className="inline-flex items-center gap-2 text-slate-300 cursor-pointer">
                <input
                  type="checkbox"
                  checked={draft.enabled !== false}
                  onChange={(e) => setDraft({ ...draft, enabled: e.target.checked })}
                  className="rounded border-slate-600 bg-slate-950 text-emerald-500"
                />
                <span>Enabled</span>
              </label>
            </div>

            {canEdit ? (
              <button
                type="submit"
                disabled={saving}
                className="w-full rounded-lg bg-amber-500 hover:bg-amber-400 disabled:opacity-60 text-slate-950 font-bold py-2 flex items-center justify-center gap-1.5 transition cursor-pointer"
              >
                {saving ? <Loader2 className="w-4 h-4 animate-spin" /> : <Plus className="w-4 h-4" />}
                <span>{draft.id ? 'Update Policy' : 'Save Leave Policy'}</span>
              </button>
            ) : null}
          </form>

          {/* Dry-Run Sandbox */}
          <div className="border-t border-slate-800 pt-4 space-y-2.5 text-xs">
            <div className="flex items-center gap-1.5 font-semibold text-indigo-300">
              <Bot className="w-4 h-4" />
              <span>Test Rule with AI Policy Judge (Dry Run)</span>
            </div>
            <div className="flex gap-2">
              <input
                type="text"
                value={sampleReason}
                onChange={(e) => setSampleReason(e.target.value)}
                placeholder="Sample driver reason..."
                className="flex-1 rounded-lg bg-slate-950 border border-slate-700 px-3 py-1.5 text-slate-100 focus:border-indigo-400 focus:outline-none"
              />
              <button
                type="button"
                onClick={handleTestJudge}
                disabled={testingJudge}
                className="px-3 py-1.5 rounded-lg bg-indigo-600 hover:bg-indigo-500 disabled:opacity-60 text-white font-semibold flex items-center gap-1.5 cursor-pointer"
              >
                {testingJudge ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Sparkles className="w-3.5 h-3.5" />}
                <span>Test</span>
              </button>
            </div>

            {judgeResult ? (
              <div className="rounded-xl border border-slate-700 bg-slate-950 p-3 space-y-1.5">
                <div className="flex items-center justify-between">
                  <span
                    className={`px-2 py-0.5 rounded-full text-[10px] font-bold ${
                      judgeResult.recommendedAction === 'PROCEED_WITH_COVER_SEARCH'
                        ? 'bg-emerald-500/20 text-emerald-300'
                        : judgeResult.recommendedAction === 'SOFT_REJECT_DRAFT'
                          ? 'bg-rose-500/20 text-rose-300'
                          : 'bg-amber-500/20 text-amber-300'
                    }`}
                  >
                    {judgeResult.recommendedAction}
                  </span>
                  <span className="font-mono text-[11px] text-slate-400">
                    Confidence: {(judgeResult.confidence * 100).toFixed(0)}% · {judgeResult.evaluatedByEngine}
                  </span>
                </div>
                <p className="text-[11px] text-slate-300">{judgeResult.reasoning}</p>
              </div>
            ) : null}
          </div>
        </div>

        {/* Right: Active Policies + Audit Log */}
        <div className="lg:col-span-7 space-y-4">
          <div className="bg-slate-900 border border-slate-800 rounded-2xl p-5 space-y-3">
            <div className="flex items-center justify-between border-b border-slate-800 pb-3">
              <div className="flex items-center gap-2">
                <ShieldAlert className="w-4 h-4 text-amber-400" />
                <h3 className="text-sm font-bold text-white">Configured Leave Policies ({policies.length})</h3>
              </div>
              <span className="text-[11px] font-mono text-slate-400">
                Safety Valves: Confidence &lt; 85% → Human · Non-Exempt → On Hold Draft
              </span>
            </div>

            {loading ? (
              <p className="text-xs text-slate-400 py-6 text-center">Loading leave policies...</p>
            ) : policies.length === 0 ? (
              <p className="text-xs text-slate-400 py-6 text-center">
                No dynamic leave restriction policies configured yet. Normal leave automation rules apply.
              </p>
            ) : (
              <div className="space-y-3">
                {policies.map((pol) => (
                  <div
                    key={pol.id}
                    className="rounded-xl border border-slate-800 bg-slate-950 p-4 space-y-2"
                  >
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <div className="flex items-center gap-2">
                        <span className="text-xs font-bold text-white">{pol.policyName}</span>
                        <span className="text-[10px] font-mono px-2 py-0.5 rounded bg-slate-800 text-slate-300">
                          P{pol.priority} · {pol.applyToRole}
                        </span>
                        {pol.requireProof ? (
                          <span className="text-[10px] font-mono px-2 py-0.5 rounded bg-indigo-500/20 text-indigo-300 inline-flex items-center gap-1">
                            <FileCheck2 className="w-3 h-3" />
                            Proof 24h
                          </span>
                        ) : null}
                      </div>

                      <div className="flex items-center gap-2 text-xs">
                        <button
                          type="button"
                          onClick={() => handleToggleEnabled(pol)}
                          disabled={!canEdit}
                          className={`px-2 py-0.5 rounded-full text-[10px] font-bold cursor-pointer ${
                            pol.enabled
                              ? 'bg-emerald-500/20 text-emerald-300'
                              : 'bg-slate-800 text-slate-400'
                          }`}
                        >
                          {pol.enabled ? 'Active' : 'Disabled'}
                        </button>
                        {canEdit ? (
                          <>
                            <button
                              type="button"
                              onClick={() => setDraft(pol)}
                              className="text-amber-400 hover:text-amber-300 text-[11px] font-semibold cursor-pointer"
                            >
                              Edit
                            </button>
                            <button
                              type="button"
                              onClick={() => handleDelete(pol.id)}
                              className="text-rose-400 hover:text-rose-300 p-1 cursor-pointer"
                              title="Delete policy"
                            >
                              <Trash2 className="w-3.5 h-3.5" />
                            </button>
                          </>
                        ) : null}
                      </div>
                    </div>

                    <p className="text-[11px] font-mono text-slate-400">
                      Window: {pol.startDate} → {pol.endDate || pol.startDate}
                    </p>
                    <p className="text-xs text-slate-300 leading-relaxed">{pol.rulePrompt}</p>
                  </div>
                ))}
              </div>
            )}
          </div>

          {auditLogs.length > 0 ? (
            <div className="bg-slate-900 border border-slate-800 rounded-2xl p-5 space-y-2">
              <div className="flex items-center gap-2 text-xs font-bold text-slate-300">
                <CheckCircle2 className="w-4 h-4 text-emerald-400" />
                <span>Policy Audit Trail (leave_policy_audit_logs)</span>
              </div>
              <div className="max-h-44 overflow-y-auto space-y-1.5 text-[11px] font-mono text-slate-400">
                {auditLogs.slice(0, 12).map((log) => (
                  <div key={log.id} className="flex items-center justify-between border-b border-slate-800/60 pb-1">
                    <span>
                      [{log.action.toUpperCase()}] {log.policyName || log.policyId} · by {log.actorName || log.actorId || 'System'}
                    </span>
                    <span>{new Date(log.timestamp).toLocaleString()}</span>
                  </div>
                ))}
              </div>
            </div>
          ) : null}
        </div>
      </div>
    </div>
  );
});
