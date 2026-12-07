import api from "../api/client";
import type { ErrorV3 } from "./form1099UtilityService";

/** Largest PDF the API accepts as a summary attachment. */
export const MAX_ATTACHMENT_BYTES = 2 * 1024 * 1024;

export interface AttachmentRecordResult {
  RecordId?: string | null;
  Info?: string;
  Status?: string;
  StatusTs?: string;
  Errors?: ErrorV3[] | null;
}

export interface AttachmentBatchResponse {
  SuccessRecords?: AttachmentRecordResult[] | null;
  ErrorRecords?: AttachmentRecordResult[] | null;
  Errors?: ErrorV3[] | null;
}

export interface ViewAttachmentResponse {
  RecordId?: string | null;
  FilePath?: string | null;
  Errors?: ErrorV3[] | null;
}

type Wrapped<T> = T | { Response: T };

/** The Go server wraps every upstream payload as { Response: ... }. */
export function unwrap<T>(result: Wrapped<T>): T {
  return result && typeof result === "object" && "Response" in result
    ? (result as { Response: T }).Response
    : (result as T);
}

/** First readable error from a batch response, an axios error, or a plain message. */
export function firstError(source: unknown, fallback: string): string {
  const any = source as any;
  const body = any?.response?.data ?? any;
  const payload = body?.Response ?? body;
  const err =
    payload?.Errors?.[0] ||
    payload?.ErrorRecords?.[0]?.Errors?.[0];
  if (err?.Message) return err.Message;
  if (typeof payload?.message === "string") return payload.message;
  if (typeof payload === "string" && payload) return payload;
  return any?.message || fallback;
}

export const attachmentService = {
  /** Uploads one PDF from the browser; the Go server base64-encodes it. */
  uploadFile: async (recordId: string, file: File) => {
    const form = new FormData();
    form.append("RecordId", recordId);
    form.append("file", file);
    const result = (await api.post("/attachment/uploadfile", form, {
      headers: { "Content-Type": "multipart/form-data" },
    })) as any as Wrapped<AttachmentBatchResponse>;
    return unwrap(result);
  },
  /** Attaches a PDF the API downloads from a public URL. */
  uploadFromUrl: async (recordId: string, filePath: string) => {
    const result = (await api.post("/attachment/upload", {
      SummaryAttachment: [{ RecordId: recordId, FilePath: filePath }],
    })) as any as Wrapped<AttachmentBatchResponse>;
    return unwrap(result);
  },
  view: async (recordId: string) => {
    const result = (await api.get("/attachment/view", {
      params: { RecordId: recordId },
    })) as any as Wrapped<ViewAttachmentResponse>;
    return unwrap(result);
  },
  delete: async (recordIds: string[]) => {
    const result = (await api.delete("/attachment/delete", {
      params: { RecordIds: recordIds.join(",") },
    })) as any as Wrapped<AttachmentBatchResponse>;
    return unwrap(result);
  },
};
