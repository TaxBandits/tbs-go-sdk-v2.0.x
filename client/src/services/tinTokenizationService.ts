import api from "../api/client";
import type { ErrorV3 } from "./form1099UtilityService";
import { unwrap } from "./attachmentService";

export const TIN_TYPES = [
  "SSN",
  "EIN",
  "QI-EIN",
  "WP-EIN",
  "WT-EIN",
  "NQI-EIN",
  "ITIN",
  "IRSN",
] as const;
export type TinType = (typeof TIN_TYPES)[number];

/** Most TINs the API tokenizes in one request. */
export const MAX_TINS_PER_REQUEST = 100;

export interface PlainTINDetail {
  SequenceId: string;
  TINType: string;
  TIN: string;
}

export interface TinTokenizationResponse {
  SuccessRecords?: { SequenceId: string; TINToken: string }[] | null;
  ErrorRecords?: { SequenceId: string; Errors?: ErrorV3[] | null }[] | null;
  Errors?: ErrorV3[] | null;
}

export const tinTokenizationService = {
  /**
   * Sends plain TINs to the Go server, which encrypts them with the configured RSA public key
   * before calling TaxBandits. Plain TINs only travel from the browser to your local server.
   */
  tokenize: async (details: PlainTINDetail[]) => {
    const result = (await api.post("/utility/tintokenize", {
      TINDetails: details,
    })) as any;
    return unwrap<TinTokenizationResponse>(result);
  },
};
