"use client";
import { useEffect, useState } from "react";
import { api } from "@/lib/api";
import { Notice } from "./services";
type Row = Record<string, string>;
export default function Appeals({ requests }: { requests: Row[] }) {
  const [items, setItems] = useState<Row[]>([]),
    [message, setMessage] = useState(""),
    [error, setError] = useState("");
  async function load() {
    setItems((await api<{ items: Row[] }>("provider/appeals")).items);
  }
  useEffect(() => {
    Promise.resolve()
      .then(load)
      .catch((e) => setError(e.message));
  }, []);
  const eligible = requests.filter((r) =>
    ["rejected", "needs-information"].includes(r.status),
  );
  return (
    <>
      {message && <Notice>{message}</Notice>}
      {error && <Notice error>{error}</Notice>}
      {eligible.length > 0 && (
        <form
          className="form-card"
          onSubmit={async (e) => {
            e.preventDefault();
            const f = new FormData(e.currentTarget);
            setError("");
            try {
              const d = await api<{ message: string }>(
                "provider/appeals",
                "POST",
                {
                  request_id: f.get("request_id"),
                  reason: f.get("reason"),
                  evidence_url: f.get("evidence_url"),
                },
              );
              setMessage(d.message);
              await load();
            } catch (e) {
              setError((e as Error).message);
            }
          }}
        >
          <h2>Appeal a verification decision</h2>
          <p>
            A different independent reviewer will consider your appeal.
            Acceptance reopens verification without publishing information.
          </p>
          <label className="field">
            Reviewed request
            <select name="request_id">
              {eligible.map((r) => (
                <option key={r.id} value={r.id}>
                  {r.name} · {r.status}
                </option>
              ))}
            </select>
          </label>
          <label className="field">
            Why should the decision be reconsidered?
            <textarea name="reason" required minLength={15} maxLength={2000} />
          </label>
          <label className="field">
            Supporting HTTPS evidence
            <input
              name="evidence_url"
              type="url"
              pattern="https://.*"
              required
              maxLength={1000}
            />
          </label>
          <button className="button">Submit verification appeal</button>
        </form>
      )}
      <div className="record-list">
        {items.map((a) => (
          <article key={a.id}>
            <h3>{a.name}</h3>
            <span className="pill">{a.status}</span>
            <p>
              {a.decision_reason ||
                "Awaiting a different independent reviewer."}
            </p>
          </article>
        ))}
      </div>
    </>
  );
}
