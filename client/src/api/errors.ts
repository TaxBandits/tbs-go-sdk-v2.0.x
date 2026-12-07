import type { ErrorV3 } from "../services/form1099UtilityService";

/**
 * Collects TaxBandits errors from a failed request, whatever shape they came in:
 * request-level `Errors`, per-record `ErrorBusinesses` / `ErrorRecipients` / `ErrorRecords`,
 * or nested `DBADetails.ErrorRecords`. The Go server wraps the upstream body as { Response }.
 * The upstream StatusCode is never in the body, so don't rely on it.
 */
export function extractApiErrors(source: unknown): ErrorV3[] {
  const any = source as any;
  const body = any?.response?.data ?? any;
  const payload = body?.Response ?? body;
  if (!payload || typeof payload !== "object") return [];

  const errors: ErrorV3[] = [];
  const add = (list: unknown) => {
    if (Array.isArray(list)) errors.push(...list.filter((e) => e && e.Message));
  };
  const addRecords = (records: unknown) => {
    if (Array.isArray(records)) records.forEach((r) => add(r?.Errors));
  };

  add(payload.Errors);
  addRecords(payload.ErrorBusinesses);
  addRecords(payload.ErrorRecipients);
  addRecords(payload.ErrorRecords);
  addRecords(payload.DBADetails?.ErrorRecords);
  return errors;
}

/** The best single message to show for a failed request. */
export function apiErrorMessage(source: unknown, fallback: string): string {
  const errors = extractApiErrors(source);
  if (errors.length > 0) return errors[0].Message;

  const any = source as any;
  const payload = any?.response?.data?.Response ?? any?.response?.data;
  // Validation errors raised by the Go server itself come back as { message }.
  if (typeof any?.response?.data?.message === "string") return any.response.data.message;
  if (typeof payload === "string" && payload.trim()) return payload;
  if (typeof payload?.Message === "string") return payload.Message;
  return fallback;
}
