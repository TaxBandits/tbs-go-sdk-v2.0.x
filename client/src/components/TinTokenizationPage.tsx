import { useMemo, useState } from "react";
import { Link } from "react-router-dom";
import {
  KeyRound,
  Plus,
  Trash2,
  Loader2,
  Copy,
  Check,
  ShieldCheck,
  AlertCircle,
  CheckCircle2,
} from "lucide-react";
import {
  tinTokenizationService,
  TIN_TYPES,
  MAX_TINS_PER_REQUEST,
  type TinTokenizationResponse,
} from "../services/tinTokenizationService";
import { firstError } from "../services/attachmentService";

interface Row {
  id: number;
  tinType: string;
  tin: string;
}

let nextId = 1;
const newRow = (tinType = "SSN"): Row => ({ id: nextId++, tinType, tin: "" });

/** Digits only; the API accepts 9 digits with or without dashes. */
const digits = (tin: string) => tin.replace(/\D/g, "");

/** Shows only the last four digits once a TIN has been sent. */
const mask = (tin: string) => {
  const d = digits(tin);
  return d.length >= 4 ? `•••-••-${d.slice(-4)}` : "•••";
};

function rowProblem(row: Row): string | null {
  if (!row.tin.trim()) return "TIN is required";
  if (digits(row.tin).length !== 9) return "TIN must have 9 digits";
  return null;
}

export default function TinTokenizationPage() {
  const [rows, setRows] = useState<Row[]>([newRow()]);
  const [showErrors, setShowErrors] = useState(false);
  const [isBusy, setIsBusy] = useState(false);
  const [requestError, setRequestError] = useState<string | null>(null);
  const [result, setResult] = useState<TinTokenizationResponse | null>(null);
  // The TINs that were sent, keyed by SequenceId, so results can be labelled without keeping plain values on screen.
  const [sent, setSent] = useState<Record<string, Row>>({});
  const [copied, setCopied] = useState<string | null>(null);

  const problems = useMemo(
    () => Object.fromEntries(rows.map((r) => [r.id, rowProblem(r)])),
    [rows],
  );
  const hasProblems = Object.values(problems).some(Boolean);

  const update = (id: number, patch: Partial<Row>) =>
    setRows((prev) => prev.map((r) => (r.id === id ? { ...r, ...patch } : r)));

  const handleSubmit = async () => {
    setShowErrors(true);
    if (hasProblems) return;

    setIsBusy(true);
    setRequestError(null);
    setResult(null);
    const map: Record<string, Row> = {};
    const details = rows.map((r, i) => {
      const seq = String(i + 1);
      map[seq] = r;
      return { SequenceId: seq, TINType: r.tinType, TIN: r.tin.trim() };
    });

    try {
      const res = await tinTokenizationService.tokenize(details);
      setSent(map);
      setResult(res);
      if (res.Errors && res.Errors.length > 0) {
        setRequestError(firstError(res, "Tokenization failed."));
      }
      // Clear the plain TINs from the form once the request has gone.
      setRows([newRow()]);
      setShowErrors(false);
    } catch (err) {
      const body = (err as any)?.response?.data?.Response;
      if (body && (body.SuccessRecords || body.ErrorRecords)) {
        setSent(map);
        setResult(body);
        setRows([newRow()]);
        setShowErrors(false);
      }
      setRequestError(firstError(err, "Tokenization failed."));
    } finally {
      setIsBusy(false);
    }
  };

  const copy = async (text: string) => {
    try {
      await navigator.clipboard.writeText(text);
      setCopied(text);
      setTimeout(() => setCopied(null), 1500);
    } catch {
      /* clipboard blocked; the token is still selectable */
    }
  };

  const copyAll = () =>
    copy(
      (result?.SuccessRecords || [])
        .map((r) => `${r.SequenceId}\t${r.TINToken}`)
        .join("\n"),
    );

  const successCount = result?.SuccessRecords?.length || 0;
  const errorCount = result?.ErrorRecords?.length || 0;

  return (
    <div className="p-8 space-y-8 max-w-5xl mx-auto w-full">
      <div>
        <nav className="flex text-xs text-slate-400 gap-2 mb-2 font-black uppercase tracking-widest">
          <Link to="/" className="hover:text-tax-orange">
            Dashboard
          </Link>
          <span>/</span>
          <span className="text-slate-600 font-bold">TIN Tokenization</span>
        </nav>
        <h2 className="text-3xl font-black text-slate-900 tracking-tight">
          TIN Tokenization
        </h2>
        <p className="text-sm text-slate-500 mt-1 max-w-2xl">
          Swap TINs for tokens you can store and send instead of the real
          number. The local server encrypts each TIN with your RSA public key
          before it goes to TaxBandits.
        </p>
      </div>

      <div className="bg-white border border-slate-200 rounded-2xl shadow-sm">
        <div className="px-6 py-4 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-2">
            <KeyRound size={16} className="text-tax-orange" />
            <h3 className="text-sm font-black text-slate-800">TINs to tokenize</h3>
            <span className="text-[11px] font-bold text-slate-400">
              {rows.length} / {MAX_TINS_PER_REQUEST}
            </span>
          </div>
        </div>

        <div className="p-6 space-y-3">
          {rows.map((row, i) => {
            const problem = showErrors ? problems[row.id] : null;
            return (
              <div key={row.id} className="flex items-start gap-3">
                <span className="w-6 pt-2.5 text-[11px] font-black text-slate-400 text-right">
                  {i + 1}
                </span>
                <select
                  value={row.tinType}
                  onChange={(e) => update(row.id, { tinType: e.target.value })}
                  aria-label={`TIN type for row ${i + 1}`}
                  className="px-3 py-2 border border-slate-200 rounded-lg text-xs font-bold text-slate-700 bg-white focus:outline-none focus:border-tax-orange"
                >
                  {TIN_TYPES.map((t) => (
                    <option key={t} value={t}>
                      {t}
                    </option>
                  ))}
                </select>
                <div className="flex-1">
                  <input
                    value={row.tin}
                    onChange={(e) => update(row.id, { tin: e.target.value })}
                    placeholder={row.tinType.endsWith("EIN") ? "00-0000000" : "000-00-0000"}
                    autoComplete="off"
                    spellCheck={false}
                    aria-label={`TIN for row ${i + 1}`}
                    className={`w-full px-3 py-2 border rounded-lg text-sm font-mono text-slate-700 focus:outline-none ${
                      problem
                        ? "border-red-300 focus:border-red-400"
                        : "border-slate-200 focus:border-tax-orange"
                    }`}
                  />
                  {problem && (
                    <p className="text-[11px] font-bold text-red-500 mt-1">{problem}</p>
                  )}
                </div>
                <button
                  type="button"
                  onClick={() =>
                    setRows((prev) =>
                      prev.length === 1 ? [newRow()] : prev.filter((r) => r.id !== row.id),
                    )
                  }
                  title="Remove row"
                  aria-label={`Remove row ${i + 1}`}
                  className="p-2 text-slate-300 hover:text-red-500 hover:bg-red-50 rounded-lg transition-colors"
                >
                  <Trash2 size={15} />
                </button>
              </div>
            );
          })}

          <button
            type="button"
            onClick={() =>
              setRows((prev) => [...prev, newRow(prev[prev.length - 1]?.tinType)])
            }
            disabled={rows.length >= MAX_TINS_PER_REQUEST}
            className="ml-9 inline-flex items-center gap-1.5 px-3 py-1.5 text-[11px] font-bold text-slate-500 border border-dashed border-slate-300 rounded-lg hover:border-tax-orange hover:text-tax-orange disabled:opacity-40 disabled:cursor-not-allowed"
          >
            <Plus size={12} /> Add TIN
          </button>
        </div>

        <div className="px-6 py-4 border-t border-slate-100 flex items-center justify-between gap-3">
          <p className="flex items-center gap-1.5 text-[11px] text-slate-400">
            <ShieldCheck size={13} /> Encrypted with AES-GCM + RSA-OAEP on the server
          </p>
          <button
            type="button"
            onClick={handleSubmit}
            disabled={isBusy}
            className="inline-flex items-center gap-2 px-5 py-2.5 bg-slate-900 text-white text-xs font-black rounded-xl hover:bg-slate-800 transition-colors disabled:opacity-50"
          >
            {isBusy && <Loader2 size={13} className="animate-spin" />}
            Tokenize
          </button>
        </div>
      </div>

      {requestError && (
        <div className="flex items-start gap-2 p-4 bg-red-50 border border-red-100 rounded-xl">
          <AlertCircle size={15} className="text-red-500 mt-0.5 shrink-0" />
          <p className="text-xs font-bold text-red-600">{requestError}</p>
        </div>
      )}

      {result && (successCount > 0 || errorCount > 0) && (
        <div className="bg-white border border-slate-200 rounded-2xl shadow-sm overflow-hidden">
          <div className="px-6 py-4 border-b border-slate-100 flex items-center justify-between">
            <div className="flex items-center gap-3 text-xs font-black">
              <span className="flex items-center gap-1 text-green-600">
                <CheckCircle2 size={14} /> {successCount} tokenized
              </span>
              {errorCount > 0 && (
                <span className="flex items-center gap-1 text-red-500">
                  <AlertCircle size={14} /> {errorCount} failed
                </span>
              )}
            </div>
            {successCount > 0 && (
              <button
                type="button"
                onClick={copyAll}
                className="inline-flex items-center gap-1.5 px-3 py-1.5 text-[11px] font-bold text-slate-600 border border-slate-200 rounded-lg hover:bg-slate-50"
              >
                <Copy size={12} /> Copy all tokens
              </button>
            )}
          </div>
          <table className="w-full text-left text-xs">
            <thead className="bg-slate-50">
              <tr>
                {["#", "Type", "TIN", "Result"].map((h) => (
                  <th
                    key={h}
                    className="px-6 py-2 font-black uppercase text-[10px] tracking-wide text-slate-500"
                  >
                    {h}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {(result.SuccessRecords || []).map((r) => (
                <tr key={`ok-${r.SequenceId}`} className="border-t border-slate-100">
                  <td className="px-6 py-3 font-bold text-slate-400">{r.SequenceId}</td>
                  <td className="px-6 py-3 font-bold text-slate-600">
                    {sent[r.SequenceId]?.tinType || "-"}
                  </td>
                  <td className="px-6 py-3 font-mono text-slate-500">
                    {sent[r.SequenceId] ? mask(sent[r.SequenceId].tin) : "-"}
                  </td>
                  <td className="px-6 py-3">
                    <div className="flex items-center gap-2">
                      <code className="font-mono text-slate-800 break-all select-all">
                        {r.TINToken}
                      </code>
                      <button
                        type="button"
                        onClick={() => copy(r.TINToken)}
                        title="Copy token"
                        aria-label="Copy token"
                        className="p-1 text-slate-400 hover:text-tax-orange shrink-0"
                      >
                        {copied === r.TINToken ? (
                          <Check size={13} className="text-green-600" />
                        ) : (
                          <Copy size={13} />
                        )}
                      </button>
                    </div>
                  </td>
                </tr>
              ))}
              {(result.ErrorRecords || []).map((r) => (
                <tr key={`err-${r.SequenceId}`} className="border-t border-slate-100 bg-red-50/40">
                  <td className="px-6 py-3 font-bold text-slate-400">{r.SequenceId}</td>
                  <td className="px-6 py-3 font-bold text-slate-600">
                    {sent[r.SequenceId]?.tinType || "-"}
                  </td>
                  <td className="px-6 py-3 font-mono text-slate-500">
                    {sent[r.SequenceId] ? mask(sent[r.SequenceId].tin) : "-"}
                  </td>
                  <td className="px-6 py-3 text-red-600 font-bold">
                    {(r.Errors || []).map((e) => e.Message).join("; ") || "Failed"}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
