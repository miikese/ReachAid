"use client";
import { useEffect, useState } from "react";
import { api } from "@/lib/api";
import { Notice, Empty } from "./services";
type Row = Record<string, string>;
export default function ListingSafety() {
  const [rows, setRows] = useState<Row[]>([]),
    [message, setMessage] = useState(""),
    [error, setError] = useState("");
  async function load() {
    setRows((await api<{ items: Row[] }>("admin/listings")).items);
  }
  useEffect(() => {
    Promise.resolve()
      .then(load)
      .catch((e) => setError(e.message));
  }, []);
  return (
    <>
      {error && <Notice error>{error}</Notice>}
      {message && <Notice>{message}</Notice>}
      <p>
        Restrictions remove information from public search. Restoring
        publication requires a new independent verification.
      </p>
      <div className="record-list">
        {rows.map((row) => (
          <article key={row.id}>
            <h2>{row.name}</h2>
            <p>
              {row.organization} · {row.publication_status} · {row.status}
            </p>
            <form
              onSubmit={async (e) => {
                e.preventDefault();
                setError("");
                const f = new FormData(e.currentTarget);
                try {
                  const d = await api<{ message: string }>(
                    "admin/listings/" + row.id + "/safety",
                    "POST",
                    { status: f.get("status"), reason: f.get("reason") },
                  );
                  setMessage(d.message);
                  await load();
                } catch (e) {
                  setError((e as Error).message);
                }
              }}
            >
              <label className="field">
                Safety restriction
                <select name="status">
                  <option value="needs-reconfirmation">
                    Hold for reconfirmation
                  </option>
                  <option value="disputed">Disputed information</option>
                  <option value="suspended">Suspend unsafe information</option>
                </select>
              </label>
              <label className="field">
                Documented reason
                <textarea
                  name="reason"
                  required
                  minLength={15}
                  maxLength={2000}
                />
              </label>
              <button className="button danger">Restrict listing</button>
            </form>
          </article>
        ))}
      </div>
      {!rows.length && !error && (
        <Empty title="No listings to review.">
          Only records in this environment appear here.
        </Empty>
      )}
    </>
  );
}
