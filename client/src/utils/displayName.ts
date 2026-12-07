type NameParts = {
  FirstNm?: string | null;
  MiddleNm?: string | null;
  LastNm?: string | null;
  Suffix?: string | null;
} | null | undefined;

/**
 * Display name for a payer or payee: the business name, or the person's full name when the
 * business name is empty (individuals filed by SSN carry their name in IndividualNm), then the
 * first non-empty fallback (a ref or id).
 */
export function displayName(
  businessNm: string | null | undefined,
  individual: NameParts,
  ...fallbacks: (string | null | undefined)[]
): string {
  const person = [individual?.FirstNm, individual?.MiddleNm, individual?.LastNm, individual?.Suffix]
    .filter(Boolean)
    .join(" ");
  return businessNm || person || fallbacks.find(Boolean) || "";
}
