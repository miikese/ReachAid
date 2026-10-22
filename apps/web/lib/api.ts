export type User = {
  id: string;
  email: string;
  name: string;
  role: string;
  email_verified: boolean;
  pilot_access: boolean;
  password_change_required: boolean;
  password_change_recommended: boolean;
  csrf: string;
};
export type Category = {
  id: string;
  name: string;
  description: string;
  parent_id: string | null;
};
export type Service = {
  field_confirmations?: Record<
    string,
    { confirmed_at: string; expires_at: string; status: string }
  >;
  id: string;
  organization_id: string;
  organization: string;
  name: string;
  description: string;
  category: string;
  country: string;
  state: string;
  city: string;
  public_address: string;
  phone: string;
  website: string;
  eligibility: string;
  cost: string;
  fee_information: string;
  accessibility: string[];
  hours: Record<string, string>;
  time_zone: string;
  languages: string[];
  trust_status: string;
  source_category: string;
  source_url: string;
  last_verified_at: string | null;
  last_availability_at: string | null;
  review_due_at: string | null;
  updated_at: string;
  latitude: number | null;
  longitude: number | null;
  is_demo: boolean;
  stale: boolean;
  open_now: boolean;
  service_status: string;
  version: number;
  match_reasons: string[];
};
export type Config = {
  demo_mode: boolean;
  release: string;
  mail_delivery: string;
  registration_open: boolean;
  release_state: string;
  freshness_days: number;
};
let csrf = "";
export class APIError extends Error {
  constructor(
    message: string,
    public readonly status: number,
  ) {
    super(message);
    this.name = "APIError";
  }
}
export function setCSRF(value: string) {
  csrf = value;
}
export async function api<T = Record<string, unknown>>(
  path: string,
  method = "GET",
  data?: unknown,
): Promise<T> {
  let response: Response;
  try {
    response = await fetch("/api/v1/" + path, {
      method,
      credentials: "same-origin",
      headers: {
        ...(method !== "GET"
          ? {
              "Content-Type": "application/json",
              "X-ReachAid-Request": "1",
              "X-CSRF-Token": csrf,
            }
          : {}),
      },
      ...(data !== undefined ? { body: JSON.stringify(data) } : {}),
      signal: AbortSignal.timeout(15000),
    });
  } catch (error) {
    const timedOut =
      error instanceof Error &&
      ["TimeoutError", "AbortError"].includes(error.name);
    throw new APIError(
      timedOut
        ? "ReachAid took too long to respond. Please retry in a moment."
        : "Could not connect to ReachAid. Check your connection and retry.",
      0,
    );
  }
  const body = await response.json().catch(() => null);
  if (!response.ok) {
    const detail = typeof body?.detail === "string" ? body.detail : "";
    throw new APIError(
      response.status === 401
        ? detail || "Please sign in again to continue."
        : response.status >= 500
          ? "ReachAid is temporarily unavailable. Please retry in a moment."
          : detail || "The request could not be completed. Please retry.",
      response.status,
    );
  }
  if (body === null)
    throw new APIError(
      "ReachAid returned an unexpected response. Please reload and retry.",
      response.status,
    );
  return body as T;
}
export const trustLabels: Record<string, string> = {
  unverified: "Not yet verified",
  "under-review": "Under review",
  verified: "Verified information",
  "needs-reconfirmation": "Needs reconfirmation",
  disputed: "Information disputed",
  suspended: "Suspended",
};
export function date(value: string | null) {
  return value
    ? new Intl.DateTimeFormat("en-NG", {
        day: "numeric",
        month: "short",
        year: "numeric",
      }).format(new Date(value))
    : "Not confirmed";
}
export function query(
  params: Record<string, string | number | boolean | undefined>,
) {
  const q = new URLSearchParams();
  Object.entries(params).forEach(([k, v]) => {
    if (v !== undefined && v !== "" && v !== false) q.set(k, String(v));
  });
  return q.toString();
}
