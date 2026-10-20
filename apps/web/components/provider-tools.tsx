"use client";
import { useState } from "react";
import { api, type Service } from "@/lib/api";
import { Notice, Empty } from "./services";

const days = [
  "monday",
  "tuesday",
  "wednesday",
  "thursday",
  "friday",
  "saturday",
  "sunday",
];
type Row = Record<string, string>;
export function Claims({
  rows,
  reload,
}: {
  rows: Row[];
  reload: () => Promise<void>;
}) {
  const [results, setResults] = useState<(Row & { claimed: boolean })[]>([]);
  const [selected, setSelected] = useState("");
  const [searched, setSearched] = useState(false);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  return (
    <>
      <section className="form-card">
        <h2>Find an existing organization</h2>
        <p>
          Search before creating an entry. Claims require independent evidence;
          existing owners must arrange transfers with an operator.
        </p>
        <form
          onSubmit={async (e) => {
            e.preventDefault();
            setError("");
            try {
              const q = String(new FormData(e.currentTarget).get("q"));
              const d = await api<{ items: (Row & { claimed: boolean })[] }>(
                "provider/organization-search?q=" + encodeURIComponent(q),
              );
              setResults(d.items);
              setSearched(true);
            } catch (e) {
              setError((e as Error).message);
            }
          }}
        >
          <label className="field">
            Facility name or public identifier
            <input name="q" minLength={3} maxLength={100} required />
          </label>
          <button className="button">Search organizations</button>
        </form>
        {error && <Notice error>{error}</Notice>}
        {message && <Notice>{message}</Notice>}
        {results.map((o) => (
          <article key={o.id}>
            <h3>{o.name}</h3>
            <p>
              {o.facility_identifier || "No public identifier recorded"} ·{" "}
              {o.claimed
                ? "Owner already assigned"
                : "Ownership not yet assigned"}
            </p>
            <button
              className="button secondary"
              disabled={o.claimed}
              onClick={() => setSelected(o.id)}
            >
              Request ownership
            </button>
          </article>
        ))}
        {searched && !results.length && (
          <Empty title="No matching organization.">
            Check spelling and location before creating a new draft.
          </Empty>
        )}
        {selected && (
          <form
            onSubmit={async (e) => {
              e.preventDefault();
              setError("");
              const f = new FormData(e.currentTarget);
              try {
                const d = await api<{ message: string }>(
                  "provider/claims",
                  "POST",
                  {
                    organization_id: selected,
                    evidence_url: f.get("evidence_url"),
                    private_note: f.get("private_note"),
                  },
                );
                setMessage(d.message);
                setSelected("");
                await reload();
              } catch (e) {
                setError((e as Error).message);
              }
            }}
          >
            <h3>Support your ownership request</h3>
            <label className="field">
              HTTPS evidence reference
              <input
                name="evidence_url"
                type="url"
                pattern="https://.*"
                maxLength={1000}
                required
              />
            </label>
            <label className="field">
              Private explanation
              <textarea
                name="private_note"
                minLength={15}
                maxLength={2000}
                required
              />
            </label>
            <p>
              Include public organizational evidence. Do not upload IDs or
              patient records.
            </p>
            <button className="button">Submit ownership claim</button>
          </form>
        )}
      </section>
      <div className="record-list">
        {rows.map((r) => (
          <article key={r.id}>
            <span className="pill">{r.status}</span>
            <h3>{r.name}</h3>
            <p>
              {r.decision_reason || "Awaiting independent ownership review."}
            </p>
          </article>
        ))}
      </div>
    </>
  );
}
export function ServiceEdit({
  service,
  reload,
}: {
  service: Service;
  reload: () => Promise<void>;
}) {
  const [editing, setEditing] = useState(false),
    [message, setMessage] = useState(""),
    [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  return (
    <>
      {message && <Notice>{message}</Notice>}
      {error && <Notice error>{error}</Notice>}
      <button
        className="button secondary"
        onClick={() => setEditing((v) => !v)}
      >
        {editing ? "Close update form" : "Propose a service update"}
      </button>
      {editing && (
        <form
          onSubmit={async (e) => {
            e.preventDefault();
            setBusy(true);
            setError("");
            const f = new FormData(e.currentTarget);
            try {
              const hours = Object.fromEntries(
                days
                  .map((day) => [
                    day,
                    String(f.get("hours_" + day) || "").trim(),
                  ])
                  .filter(([, value]) => value),
              );
              const d = await api<{ message: string }>(
                "provider/services/" + service.id,
                "PATCH",
                {
                  version: service.version,
                  name: f.get("name"),
                  description: f.get("description"),
                  phone: f.get("phone"),
                  website: f.get("website"),
                  hours,
                  accessibility: f.getAll("accessibility"),
                  evidence_url: f.get("evidence_url"),
                  cost: f.get("cost"),
                  fee_information: f.get("fee_information"),
                },
              );
              setMessage(d.message);
              setEditing(false);
              await reload();
            } catch (e) {
              setError((e as Error).message);
            } finally {
              setBusy(false);
            }
          }}
        >
          <label className="field">
            Updated service name
            <input
              name="name"
              defaultValue={service.name}
              minLength={3}
              maxLength={160}
              required
            />
          </label>
          <label className="field">
            Updated description
            <textarea
              name="description"
              defaultValue={service.description}
              minLength={15}
              maxLength={3000}
              required
            />
          </label>
          <label className="field">
            Public international phone
            <input
              name="phone"
              defaultValue={service.phone}
              pattern="\+[1-9][0-9]{6,14}"
            />
          </label>
          <label className="field">
            Public HTTPS website
            <input
              name="website"
              defaultValue={service.website}
              type="url"
              pattern="https://.*"
              maxLength={1000}
            />
          </label>
          <label className="field">
            Fee category
            <select name="cost" defaultValue={service.cost}>
              <option value="unknown">Not confirmed</option>
              <option value="free">Free</option>
              <option value="paid">Paid</option>
              <option value="sliding-scale">Sliding scale</option>
            </select>
          </label>
          <label className="field">
            Public fee information (optional)
            <textarea
              name="fee_information"
              defaultValue={service.fee_information || ""}
              maxLength={1000}
            />
            <small>
              Use only fees the organization authorizes for public disclosure,
              including currency and conditions where known.
            </small>
          </label>
          <fieldset>
            <legend>Opening hours</legend>
            <p>
              Leave unconfirmed days empty. Use same-day ranges such as
              08:00-17:00.
            </p>
            {days.map((day) => (
              <label className="field" key={day}>
                {day[0].toUpperCase() + day.slice(1)}
                <input
                  name={"hours_" + day}
                  defaultValue={service.hours[day] || ""}
                  placeholder="08:00-17:00"
                  pattern="[0-9]{2}:[0-9]{2}-[0-9]{2}:[0-9]{2}"
                />
              </label>
            ))}
          </fieldset>
          {[
            ["step-free", "Step-free access"],
            ["accessible-toilet", "Accessible toilet"],
            ["sign-language", "Sign-language support"],
          ].map(([v, label]) => (
            <label className="checkbox-label" key={v}>
              <input
                type="checkbox"
                name="accessibility"
                value={v}
                defaultChecked={service.accessibility.includes(v)}
              />
              {label}
            </label>
          ))}
          <label className="field">
            Evidence reference (optional)
            <input
              name="evidence_url"
              type="url"
              pattern="https://.*"
              maxLength={1000}
            />
          </label>
          <button className="button" disabled={busy}>
            Submit proposed update
          </button>
        </form>
      )}
    </>
  );
}
