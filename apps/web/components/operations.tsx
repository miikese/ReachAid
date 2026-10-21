"use client";
import { useEffect, useState } from "react";
import Link from "next/link";
import { api, date } from "@/lib/api";
import { Notice } from "./services";
type OperationsData = {
  database: string;
  application: string;
  email_provider: string;
  email_pending: number;
  email_failed: number;
  email_expired_24h: number;
  pending_claims: number;
  pending_changes: number;
  pending_verifications: number;
  open_reports: number;
  stale_listings: number;
  alerts: string[];
  backups: string;
  checked_at: string;
  api_requests_5m: number;
  api_errors_5m: number;
  last_backup_status: string;
  last_backup_at: string | null;
};
export default function Operations() {
  const [data, setData] = useState<OperationsData | null>(null),
    [error, setError] = useState("");
  async function load() {
    try {
      setData(await api<OperationsData>("admin/operations"));
      setError("");
    } catch (e) {
      setError((e as Error).message);
    }
  }
  useEffect(() => {
    Promise.resolve().then(load);
  }, []);
  return (
    <section className="form-card">
      <h2>Operational health</h2>
      <button className="button secondary" onClick={load}>
        Refresh operational checks
      </button>
      {error && <Notice error>{error}</Notice>}
      {data && (
        <>
          <p>
            Application {data.application} · Database {data.database} · Email{" "}
            {data.email_provider}
          </p>
          <dl>
            {(
              [
                ["email_pending", "Email awaiting delivery"],
                ["email_failed", "Email with exhausted retries"],
                ["email_expired_24h", "Expired email in the past day"],
                ["pending_claims", "Ownership decisions"],
                ["pending_changes", "Service change decisions"],
                ["pending_verifications", "Verification decisions"],
                ["open_reports", "Open corrections"],
                ["stale_listings", "Listings due for reconfirmation"],
              ] as const
            ).map(([k, label]) => (
              <div key={k}>
                <dt>{label}</dt>
                <dd>{data[k]}</dd>
              </div>
            ))}
          </dl>
          {data.alerts.map((a) => (
            <Notice error key={a}>
              {a}
            </Notice>
          ))}
          <p>
            Recent API server errors: {data.api_errors_5m} /{" "}
            {data.api_requests_5m} requests in the current five-minute window.
          </p>
          <p>
            Last scheduled backup: {data.last_backup_status} ·{" "}
            {data.last_backup_at
              ? date(data.last_backup_at)
              : "No backup report"}
            .
          </p>
          <p>{data.backups}</p>
          <small>
            Checked {new Date(data.checked_at).toLocaleString("en-NG")}. Refresh
            for current queue counts.
          </small>
        </>
      )}
      <p>
        <Link href="/dashboard/security/">Confirm operator authentication</Link>
      </p>
    </section>
  );
}
