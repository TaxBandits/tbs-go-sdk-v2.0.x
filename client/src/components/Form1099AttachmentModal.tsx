import { useCallback, useEffect, useRef, useState } from "react";
import {
  Paperclip,
  X,
  Loader2,
  UploadCloud,
  FileText,
  Trash2,
  ExternalLink,
  CheckCircle2,
} from "lucide-react";
import { motion, AnimatePresence } from "motion/react";
import {
  form1099UtilityService,
  type Form1099UtilityListRecords,
} from "../services/form1099UtilityService";
import {
  attachmentService,
  firstError,
  MAX_ATTACHMENT_BYTES,
} from "../services/attachmentService";

interface Form1099AttachmentModalProps {
  record: Form1099UtilityListRecords | null;
  onClose: () => void;
}

function formatSize(bytes: number): string {
  return bytes < 1024 * 1024
    ? `${(bytes / 1024).toFixed(1)} KB`
    : `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
}

/** Checks the file locally so obvious mistakes never reach the server. */
function validateFile(file: File): string | null {
  const isPdf =
    file.type === "application/pdf" || file.name.toLowerCase().endsWith(".pdf");
  if (!isPdf) return "Only PDF files can be attached.";
  if (file.size === 0) return "The selected file is empty.";
  if (file.size > MAX_ATTACHMENT_BYTES) {
    return `The file is ${formatSize(file.size)}. The limit is ${formatSize(MAX_ATTACHMENT_BYTES)}.`;
  }
  return null;
}

export default function Form1099AttachmentModal({
  record,
  onClose,
}: Form1099AttachmentModalProps) {
  const inputRef = useRef<HTMLInputElement>(null);
  const [existingUrl, setExistingUrl] = useState<string | null>(null);
  const [isLoadingExisting, setIsLoadingExisting] = useState(false);
  const [file, setFile] = useState<File | null>(null);
  const [isDragging, setIsDragging] = useState(false);
  const [isBusy, setIsBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);

  const loadExisting = useCallback((recordId: string) => {
    setIsLoadingExisting(true);
    attachmentService
      .view(recordId)
      .then((res) => setExistingUrl(res.FilePath || null))
      // "No attachment yet" comes back as an error; treat it as empty, not a failure.
      .catch(() => setExistingUrl(null))
      .finally(() => setIsLoadingExisting(false));
  }, []);

  useEffect(() => {
    setFile(null);
    setError(null);
    setSuccess(null);
    setExistingUrl(null);
    if (record) loadExisting(record.RecordId);
  }, [record, loadExisting]);

  const pickFile = (picked: File | undefined | null) => {
    setSuccess(null);
    if (!picked) return;
    const problem = validateFile(picked);
    setError(problem);
    setFile(problem ? null : picked);
  };

  const handleUpload = async () => {
    if (!record || !file) return;
    setIsBusy(true);
    setError(null);
    setSuccess(null);
    try {
      const res = await attachmentService.uploadFile(record.RecordId, file);
      if (res.SuccessRecords && res.SuccessRecords.length > 0) {
        setSuccess(res.SuccessRecords[0].Info || "Attachment uploaded.");
        setFile(null);
        if (inputRef.current) inputRef.current.value = "";
        loadExisting(record.RecordId);
      } else {
        setError(firstError(res, "The attachment could not be uploaded."));
      }
    } catch (err) {
      setError(firstError(err, "The attachment could not be uploaded."));
    } finally {
      setIsBusy(false);
    }
  };

  const handleDelete = async () => {
    if (!record) return;
    if (!window.confirm("Remove the attachment from this record?")) return;
    setIsBusy(true);
    setError(null);
    setSuccess(null);
    try {
      const res = await attachmentService.delete([record.RecordId]);
      if (res.SuccessRecords && res.SuccessRecords.length > 0) {
        setSuccess("Attachment removed.");
        setExistingUrl(null);
      } else {
        setError(firstError(res, "The attachment could not be removed."));
      }
    } catch (err) {
      setError(firstError(err, "The attachment could not be removed."));
    } finally {
      setIsBusy(false);
    }
  };

  return (
    <AnimatePresence>
      {record && (
        <>
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            onClick={isBusy ? undefined : onClose}
            className="fixed inset-0 bg-slate-900/40 backdrop-blur-sm z-[100]"
          />
          <motion.div
            initial={{ opacity: 0, scale: 0.96, y: 10 }}
            animate={{ opacity: 1, scale: 1, y: 0 }}
            exit={{ opacity: 0, scale: 0.96, y: 10 }}
            className="fixed inset-0 z-[101] flex items-center justify-center p-6 pointer-events-none"
          >
            <div className="pointer-events-auto bg-white rounded-2xl shadow-2xl w-full max-w-lg max-h-[85vh] flex flex-col border border-slate-200">
              <div className="flex items-start justify-between px-6 py-5 border-b border-slate-100 shrink-0">
                <div className="flex items-start gap-3">
                  <div className="w-9 h-9 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center shrink-0">
                    <Paperclip size={16} />
                  </div>
                  <div>
                    <h3 className="text-base font-black text-slate-800 tracking-tight">
                      Attachment
                    </h3>
                    <p className="text-xs text-slate-400">
                      {record.FormType} · {record.RecipientNm || "Record"} ·{" "}
                      {record.RecordId}
                    </p>
                  </div>
                </div>
                <button
                  type="button"
                  onClick={onClose}
                  disabled={isBusy}
                  title="Close"
                  aria-label="Close"
                  className="p-1 text-slate-400 hover:text-slate-700 transition-colors disabled:opacity-40"
                >
                  <X size={18} />
                </button>
              </div>

              <div className="flex-1 overflow-y-auto custom-scrollbar p-5 space-y-4 bg-slate-50">
                <div className="bg-white border border-slate-200 rounded-xl p-4">
                  <p className="text-[10px] font-black uppercase text-slate-400 tracking-widest mb-2">
                    Current attachment
                  </p>
                  {isLoadingExisting ? (
                    <div className="flex items-center gap-2 text-xs font-bold text-slate-400">
                      <Loader2 size={14} className="animate-spin" /> Checking...
                    </div>
                  ) : existingUrl ? (
                    <div className="flex items-center justify-between gap-3">
                      <a
                        // FilePath is a private, SSE-C encrypted S3 key; stream it through the server's S3 proxy.
                        href={form1099UtilityService.getDraftPdfFileUrl(existingUrl)}
                        target="_blank"
                        rel="noreferrer"
                        className="inline-flex items-center gap-1.5 text-xs font-bold text-blue-600 hover:underline"
                      >
                        <ExternalLink size={13} /> View attached PDF
                      </a>
                      <button
                        type="button"
                        onClick={handleDelete}
                        disabled={isBusy}
                        className="inline-flex items-center gap-1.5 px-3 py-1.5 text-[11px] font-bold text-red-600 bg-red-50 border border-red-100 rounded-lg hover:bg-red-100 disabled:opacity-50"
                      >
                        <Trash2 size={12} /> Remove
                      </button>
                    </div>
                  ) : (
                    <p className="text-xs font-bold text-slate-400">
                      No attachment on this record.
                    </p>
                  )}
                </div>

                <div
                  role="button"
                  tabIndex={0}
                  onClick={() => inputRef.current?.click()}
                  onKeyDown={(e) => {
                    if (e.key === "Enter" || e.key === " ") inputRef.current?.click();
                  }}
                  onDragOver={(e) => {
                    e.preventDefault();
                    setIsDragging(true);
                  }}
                  onDragLeave={() => setIsDragging(false)}
                  onDrop={(e) => {
                    e.preventDefault();
                    setIsDragging(false);
                    pickFile(e.dataTransfer.files?.[0]);
                  }}
                  className={`flex flex-col items-center justify-center gap-2 px-4 py-8 border-2 border-dashed rounded-xl cursor-pointer transition-colors ${
                    isDragging
                      ? "border-tax-orange bg-orange-50"
                      : "border-slate-200 bg-white hover:border-tax-orange"
                  }`}
                >
                  <UploadCloud className="text-slate-400" size={26} />
                  <p className="text-xs font-bold text-slate-600">
                    {existingUrl ? "Drop a PDF to replace it" : "Drop a PDF here"}, or click to choose
                  </p>
                  <p className="text-[11px] text-slate-400">
                    PDF only, up to {formatSize(MAX_ATTACHMENT_BYTES)}
                  </p>
                  <input
                    ref={inputRef}
                    type="file"
                    accept="application/pdf,.pdf"
                    className="hidden"
                    onChange={(e) => pickFile(e.target.files?.[0])}
                  />
                </div>

                {file && (
                  <div className="flex items-center gap-3 bg-white border border-slate-200 rounded-xl px-4 py-3">
                    <FileText size={16} className="text-slate-400 shrink-0" />
                    <div className="min-w-0 flex-1">
                      <p className="text-xs font-bold text-slate-700 truncate">
                        {file.name}
                      </p>
                      <p className="text-[11px] text-slate-400">
                        {formatSize(file.size)}
                      </p>
                    </div>
                    <button
                      type="button"
                      onClick={() => {
                        setFile(null);
                        if (inputRef.current) inputRef.current.value = "";
                      }}
                      disabled={isBusy}
                      title="Clear"
                      aria-label="Clear selected file"
                      className="p-1 text-slate-400 hover:text-slate-700"
                    >
                      <X size={14} />
                    </button>
                  </div>
                )}

                {error && (
                  <div className="p-3 bg-red-50 border border-red-100 rounded-xl">
                    <p className="text-xs font-bold text-red-600">{error}</p>
                  </div>
                )}
                {success && (
                  <div className="flex items-center gap-2 p-3 bg-green-50 border border-green-100 rounded-xl">
                    <CheckCircle2 size={14} className="text-green-600" />
                    <p className="text-xs font-bold text-green-700">{success}</p>
                  </div>
                )}
              </div>

              <div className="px-5 py-4 border-t border-slate-100 flex justify-end gap-2 shrink-0">
                <button
                  type="button"
                  onClick={onClose}
                  disabled={isBusy}
                  className="px-5 py-2.5 text-slate-600 text-xs font-black rounded-xl hover:bg-slate-100 transition-colors disabled:opacity-50"
                >
                  Close
                </button>
                <button
                  type="button"
                  onClick={handleUpload}
                  disabled={!file || isBusy}
                  className="inline-flex items-center gap-2 px-5 py-2.5 bg-slate-900 text-white text-xs font-black rounded-xl hover:bg-slate-800 transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
                >
                  {isBusy && <Loader2 size={13} className="animate-spin" />}
                  Upload
                </button>
              </div>
            </div>
          </motion.div>
        </>
      )}
    </AnimatePresence>
  );
}
