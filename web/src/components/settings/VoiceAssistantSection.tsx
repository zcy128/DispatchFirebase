import { memo, useMemo, useState } from 'react';
import { aiService } from '../../services/aiService';
import { AssistantVoiceResponse, MCPTokenResponse } from '../../types/ai';
import { useI18n } from '../../contexts/I18nContext';
import { useScheduledReset } from './useScheduledReset';
import {
  AlertCircle,
  CheckCircle2,
  Mic,
  Play,
  Smartphone,
  Zap,
} from 'lucide-react';

const DEFAULT_SERVER_URL = 'https://dispatch-api-337919645491.northamerica-northeast1.run.app';

export const VoiceAssistantSection = memo(function VoiceAssistantSection() {
  const { isFrench } = useI18n();
  const scheduleReset = useScheduledReset();

  const [ttlDays, setTtlDays] = useState<number>(90);
  const [tokenInfo, setTokenInfo] = useState<MCPTokenResponse | null>(null);
  const [tokenLoading, setTokenLoading] = useState(false);
  const [tokenError, setTokenError] = useState<string | null>(null);
  const [copiedKey, setCopiedKey] = useState<string | null>(null);

  const [previewLoading, setPreviewLoading] = useState(false);
  const [previewResult, setPreviewResult] = useState<AssistantVoiceResponse | null>(null);
  const [previewError, setPreviewError] = useState<string | null>(null);

  const baseUrl = useMemo(() => {
    const raw = tokenInfo?.serverUrl || DEFAULT_SERVER_URL;
    return raw.replace(/\/+$/, '');
  }, [tokenInfo]);

  const fastShiftsUrl = useMemo(
    () => `${baseUrl}/api/assistant/shifts/today${isFrench ? '?lang=fr' : ''}`,
    [baseUrl, isFrench]
  );

  const chatUrl = useMemo(() => `${baseUrl}/api/assistant/chat`, [baseUrl]);

  const authHeaderValue = useMemo(
    () => `Bearer ${tokenInfo?.token || '<YOUR_PERSONAL_ACCESS_TOKEN>'}`,
    [tokenInfo]
  );

  const handleGenerateToken = async () => {
    setTokenLoading(true);
    setTokenError(null);
    try {
      const res = await aiService.generateMCPToken(ttlDays);
      setTokenInfo(res);
    } catch (err: any) {
      setTokenError(
        err?.message ||
          (isFrench
            ? 'Échec de la génération du jeton vocal'
            : 'Failed to generate voice assistant token')
      );
    } finally {
      setTokenLoading(false);
    }
  };

  const handleTestVoiceSummary = async () => {
    setPreviewLoading(true);
    setPreviewError(null);
    try {
      const res = await aiService.getTodayShiftsVoiceSummary(isFrench ? 'fr' : 'en');
      setPreviewResult(res);
    } catch (err: any) {
      setPreviewError(
        err?.message ||
          (isFrench
            ? 'Impossible de récupérer le résumé vocal des quarts'
            : 'Failed to fetch today shift voice summary')
      );
    } finally {
      setPreviewLoading(false);
    }
  };

  const handleCopy = (key: string, text: string) => {
    if (typeof navigator !== 'undefined' && navigator.clipboard) {
      navigator.clipboard.writeText(text).catch(() => {});
    }
    setCopiedKey(key);
    scheduleReset(() => setCopiedKey(null), 2500);
  };

  return (
    <div className="bg-slate-900 border border-slate-800 rounded-2xl p-6 space-y-4">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 border-b border-slate-800 pb-3">
        <div className="flex items-center space-x-3">
          <div className="p-2 bg-gradient-to-tr from-violet-500 to-fuchsia-600 text-white rounded-lg shadow-md">
            <Mic className="w-5 h-5" />
          </div>
          <div>
            <h2 className="text-sm font-bold text-white flex flex-wrap items-center gap-2">
              <span>
                {isFrench
                  ? 'Assistant Vocal (iOS Siri & Android Shortcuts)'
                  : 'Voice Assistant (iOS Siri & Android Shortcuts)'}
              </span>
              <span className="text-[10px] font-mono px-2 py-0.5 rounded-full bg-violet-500/20 text-violet-300 border border-violet-500/30">
                iOS · Android · RBAC
              </span>
            </h2>
            <p className="text-xs text-slate-400">
              {isFrench
                ? 'Demandez à Siri ou Android combien de quarts sont prévus aujourd\'hui. La portée suit strictement vos droits (flotte complète ou vos propres quarts).'
                : 'Ask Siri or Android how many shifts are scheduled today. Results are strictly scoped to your role (fleet overview or your assigned shifts).'}
            </p>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <select
            aria-label={isFrench ? 'Durée du jeton' : 'Token validity'}
            value={ttlDays}
            onChange={(e) => setTtlDays(Number(e.target.value))}
            className="px-2.5 py-2 rounded-xl bg-slate-950 border border-slate-700 text-xs text-slate-200 focus:outline-none focus:border-violet-500"
          >
            <option value={30}>{isFrench ? '30 jours' : '30 days'}</option>
            <option value={90}>{isFrench ? '90 jours' : '90 days'}</option>
            <option value={365}>{isFrench ? '365 jours' : '365 days'}</option>
          </select>

          <button
            type="button"
            onClick={handleGenerateToken}
            disabled={tokenLoading}
            className="inline-flex items-center space-x-2 px-3.5 py-2 rounded-xl text-xs font-semibold bg-violet-600 hover:bg-violet-500 disabled:opacity-50 text-white shadow-sm transition-colors"
          >
            <Zap className="w-3.5 h-3.5" />
            <span>
              {tokenLoading
                ? isFrench
                  ? 'Génération...'
                  : 'Generating...'
                : tokenInfo
                ? isFrench
                  ? 'Régénérer le jeton'
                  : 'Rotate Token'
                : isFrench
                ? 'Générer mon jeton'
                : 'Generate My Token'}
            </span>
          </button>

          <button
            type="button"
            onClick={handleTestVoiceSummary}
            disabled={previewLoading}
            className="inline-flex items-center space-x-1.5 px-3 py-2 rounded-xl text-xs font-semibold bg-slate-800 hover:bg-slate-700 disabled:opacity-50 text-slate-200 border border-slate-700 transition-colors"
          >
            <Play className="w-3.5 h-3.5 text-emerald-400" />
            <span>
              {previewLoading
                ? isFrench
                  ? 'Test...'
                  : 'Testing...'
                : isFrench
                ? 'Tester aujourd\'hui'
                : 'Test Today'}
            </span>
          </button>
        </div>
      </div>

      {tokenError && (
        <div className="p-3 rounded-xl bg-rose-950/60 border border-rose-800 text-rose-300 text-xs flex items-center space-x-2">
          <AlertCircle className="w-4 h-4 shrink-0" />
          <span>{tokenError}</span>
        </div>
      )}

      {previewError && (
        <div className="p-3 rounded-xl bg-rose-950/60 border border-rose-800 text-rose-300 text-xs flex items-center space-x-2">
          <AlertCircle className="w-4 h-4 shrink-0" />
          <span>{previewError}</span>
        </div>
      )}

      {previewResult && (
        <div className="p-4 bg-emerald-950/30 rounded-xl border border-emerald-500/30 space-y-1.5 text-xs">
          <div className="flex flex-wrap items-center justify-between gap-2 text-emerald-300 font-semibold">
            <span className="flex items-center space-x-1.5">
              <CheckCircle2 className="w-4 h-4" />
              <span>
                {isFrench ? 'Réponse vocale en direct' : 'Live Voice Reply Preview'}
              </span>
            </span>
            <span className="font-mono text-[10px] text-emerald-200/80">
              {previewResult.date} · scope: {previewResult.summary?.scope || 'direct'}
            </span>
          </div>
          <p className="text-slate-100 leading-relaxed">{previewResult.reply}</p>
        </div>
      )}

      {tokenInfo && (
        <div className="p-4 bg-slate-950 rounded-xl border border-violet-500/30 space-y-3 text-xs">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center space-x-2 text-violet-300 font-semibold">
              <CheckCircle2 className="w-4 h-4 text-emerald-400" />
              <span>
                {isFrench ? 'Jeton personnel actif pour' : 'Personal Access Token issued for'}{' '}
                <strong className="text-white">{tokenInfo.user.email}</strong> (Role:{' '}
                <code className="px-1.5 py-0.5 rounded bg-slate-900 text-amber-300">
                  {tokenInfo.user.role}
                </code>
                )
              </span>
            </div>
            <span className="text-[11px] text-slate-400 font-mono">
              {isFrench ? 'Expire le' : 'Expires'}:{' '}
              {new Date(tokenInfo.expiresAt).toLocaleDateString()}
            </span>
          </div>

          <div className="flex items-center space-x-2">
            <input
              type="text"
              readOnly
              value={authHeaderValue}
              className="w-full px-3 py-1.5 rounded-lg bg-slate-900 border border-slate-800 font-mono text-[11px] text-emerald-300 focus:outline-none"
            />
            <button
              type="button"
              onClick={() => handleCopy('authHeader', authHeaderValue)}
              className="shrink-0 px-3 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 text-[11px] font-medium border border-slate-700"
            >
              {copiedKey === 'authHeader'
                ? isFrench
                  ? 'Copié ✓'
                  : 'Copied ✓'
                : isFrench
                ? 'Copier Bearer'
                : 'Copy Bearer'}
            </button>
          </div>
        </div>
      )}

      <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-xs">
        <div className="p-4 bg-slate-950 rounded-xl border border-slate-800 space-y-2.5">
          <div className="flex items-center justify-between gap-2">
            <span className="font-semibold text-violet-300 flex items-center space-x-1.5">
              <Smartphone className="w-3.5 h-3.5" />
              <span>
                {isFrench
                  ? '1. iOS Siri Shortcuts (Mode rapide)'
                  : '1. iOS Siri Shortcuts (Fast Direct)'}
              </span>
            </span>
            <button
              type="button"
              onClick={() => handleCopy('fastUrl', fastShiftsUrl)}
              className="px-2 py-1 rounded bg-slate-900 hover:bg-slate-800 text-slate-300 text-[10px] border border-slate-800"
            >
              {copiedKey === 'fastUrl' ? 'Copied ✓' : 'Copy URL'}
            </button>
          </div>
          <code className="block p-2 rounded-lg bg-slate-900 border border-slate-800/80 text-[10px] font-mono text-cyan-300 break-all">
            GET {fastShiftsUrl}
          </code>
          <ol className="list-decimal list-inside space-y-1 text-[11px] text-slate-400">
            <li>
              {isFrench
                ? 'Ajoutez « Obtenir le contenu de l\'URL » (GET) avec l\'en-tête Authorization: Bearer <jeton>.'
                : 'Add "Get Contents of URL" (GET) with header Authorization: Bearer <token>.'}
            </li>
            <li>
              {isFrench
                ? 'Ajoutez « Obtenir la valeur du dictionnaire » pour la clé reply.'
                : 'Add "Get Dictionary Value" for key reply.'}
            </li>
            <li>
              {isFrench
                ? 'Ajoutez « Énoncer le texte » et « Afficher le résultat », puis nommez le raccourci « Quarts aujourd\'hui ».'
                : 'Add "Speak Text" and "Show Result", then name the shortcut "Today Shifts".'}
            </li>
          </ol>
        </div>

        <div className="p-4 bg-slate-950 rounded-xl border border-slate-800 space-y-2.5">
          <div className="flex items-center justify-between gap-2">
            <span className="font-semibold text-emerald-300 flex items-center space-x-1.5">
              <Smartphone className="w-3.5 h-3.5" />
              <span>
                {isFrench
                  ? '2. Android HTTP Shortcuts / Voix libre'
                  : '2. Android HTTP Shortcuts / Natural Voice'}
              </span>
            </span>
            <button
              type="button"
              onClick={() => handleCopy('chatUrl', chatUrl)}
              className="px-2 py-1 rounded bg-slate-900 hover:bg-slate-800 text-slate-300 text-[10px] border border-slate-800"
            >
              {copiedKey === 'chatUrl' ? 'Copied ✓' : 'Copy URL'}
            </button>
          </div>
          <code className="block p-2 rounded-lg bg-slate-900 border border-slate-800/80 text-[10px] font-mono text-emerald-300 break-all">
            POST {chatUrl} {'{"text": "How many shifts today?"}'}
          </code>
          <ol className="list-decimal list-inside space-y-1 text-[11px] text-slate-400">
            <li>
              {isFrench
                ? 'Sur Android, utilisez HTTP Shortcuts (gratuit) ou MacroDroid avec GET /shifts/today ou POST /chat.'
                : 'On Android, use HTTP Shortcuts (free) or MacroDroid with GET /shifts/today or POST /chat.'}
            </li>
            <li>
              {isFrench
                ? 'Lisez le champ JSON reply par synthèse vocale (TTS) ou affichez-le en notification/widget.'
                : 'Extract JSON key reply to speak via TTS or display as a home-screen widget / toast.'}
            </li>
            <li>
              {isFrench
                ? 'Fonctionne aussi sur iOS en remplaçant GET par POST + « Dicter le texte ».'
                : 'Also works on iOS by adding "Dictate Text" and sending it as JSON {"text": "..."}.'}
            </li>
          </ol>
        </div>
      </div>
    </div>
  );
});
