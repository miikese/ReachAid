"use client";
import { useCallback, useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { api, date, query } from "@/lib/api";
import {
  type Complaint,
  type CaseDetail,
  caseStatuses,
  caseLabel,
} from "@/lib/complaints";
import { useApp } from "./shell";
import { Notice, Empty } from "./services";

export default function Complaints({
  mode = "user",
  create = false,
}: {
  mode?: "user" | "admin" | "super";
  create?: boolean;
}) {
  const { user } = useApp(),
    router = useRouter();
  const staff = mode !== "user",
    superAdmin = mode === "super";
  const base = superAdmin
    ? "super-admin/complaints"
    : staff
      ? "admin/complaints"
      : "complaints";
  const [items, setItems] = useState<Complaint[]>([]),
    [categories, setCategories] = useState<{ id: string; name: string }[]>([]),
    [admins, setAdmins] = useState<
      { id: string; name: string; role: string; suspended: boolean }[]
    >([]);
  const [detail, setDetail] = useState<CaseDetail | null>(null),
    [selected, setSelected] = useState(""),
    [purpose, setPurpose] = useState(""),
    [loadedFor, setLoadedFor] = useState("");
  const [error, setError] = useState(""),
    [message, setMessage] = useState(""),
    [busy, setBusy] = useState(false),
    [offset, setOffset] = useState(0),
    [hasMore, setHasMore] = useState(false);
  const [filters, setFilters] = useState<Record<string, string>>({});
  const submissionKey = useRef<string | null>(null);
  const load = useCallback(async () => {
    if (!user) return;
    try {
      const [data, cats] = await Promise.all([
        api<{ items: Complaint[]; has_more: boolean }>(
          base + "?" + query({ ...filters, offset, limit: 25 }),
        ),
        api<{ items: { id: string; name: string }[] }>("complaints/categories"),
      ]);
      setItems(data.items);
      setHasMore(data.has_more);
      setCategories(cats.items);
      setLoadedFor(user.id);
      setError("");
      if (superAdmin)
        setAdmins(
          (
            await api<{
              items: {
                id: string;
                name: string;
                role: string;
                suspended: boolean;
              }[];
            }>("super-admin/admins?limit=100")
          ).items,
        );
    } catch (e) {
      setError((e as Error).message);
    }
  }, [user, base, filters, offset, superAdmin]);
  const open = useCallback(
    async (id: string, reason: string, offset = 0) => {
      setError("");
      setDetail(null);
      try {
        setDetail(
          await api<CaseDetail>(
            base +
              "/" +
              id +
              "?" +
              query({ purpose: reason, offset, limit: 25 }),
          ),
        );
        setLoadedFor(user?.id || "");
        setSelected(id);
      } catch (e) {
        setError((e as Error).message);
      }
    },
    [base, user],
  );
  useEffect(() => {
    Promise.resolve().then(load);
  }, [load]);
  useEffect(() => {
    Promise.resolve().then(() => {
      const id = new URLSearchParams(location.search).get("case") || "";
      setSelected(id);
      setDetail(null);
      if (id && !staff && user) open(id, "");
    });
  }, [staff, user?.id, open, user]);
  if (!user)
    return (
      <div className="container content-page">
        <h1>Private complaints</h1>
        <p>Sign in to submit and track a private concern.</p>
        <Link className="button" href="/login/?next=/dashboard/complaints/">
          Sign in
        </Link>
      </div>
    );
  if (staff && !["admin", "super_admin"].includes(user.role))
    return (
      <div className="container content-page">
        <h1>Restricted workspace</h1>
        <Notice error>An approved administrator account is required.</Notice>
      </div>
    );
  const act = async (
    event: React.FormEvent<HTMLFormElement>,
    action: string,
  ) => {
    event.preventDefault();
    if (!detail) return;
    setBusy(true);
    setError("");
    setMessage("");
    const form = event.currentTarget,
      f = new FormData(form);
    const data: Record<string, unknown> = { version: detail.complaint.version };
    for (const key of ["body", "reason", "status", "assigned_to", "priority"])
      if (f.has(key)) data[key] = f.get(key);
    try {
      const d = await api<{ message: string }>(
        base + "/" + detail.complaint.id + "/" + action,
        action === "status" ? "PATCH" : "POST",
        data,
      );
      setMessage(d.message);
      form.reset();
      await open(detail.complaint.id, purpose);
      await load();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="container content-page">
      <p className="eyebrow">
        {superAdmin
          ? "PLATFORM OVERSIGHT"
          : staff
            ? "ASSIGNED CASEWORK"
            : "YOUR PRIVATE SPACE"}
      </p>
      <h1>
        {create
          ? "Tell us what needs attention."
          : "A concern shared. A clear next step."}
      </h1>
      <p>
        Complaints are private. Case closure records an administrative decision;
        it does not independently confirm that a community problem is resolved.
        ReachAid does not provide emergency response.
      </p>
      <nav className="workspace-nav" aria-label="Complaint navigation">
        <Link href="/dashboard/">My account</Link>
        <Link href="/dashboard/complaints/">My complaints</Link>
        <Link href="/dashboard/complaints/new/">Submit a complaint</Link>
        {staff && <Link href="/admin/">Operations</Link>}
        {superAdmin && <Link href="/super-admin/">Super administrator</Link>}
        <Link href="/dashboard/security/">Account security</Link>
      </nav>
      {error && <Notice error>{error}</Notice>}
      {message && <Notice>{message}</Notice>}
      {create ? (
        <form
          className="form-card"
          onSubmit={async (e) => {
            e.preventDefault();
            setBusy(true);
            setError("");
            const f = new FormData(e.currentTarget);
            submissionKey.current ??= crypto.randomUUID();
            try {
              const d = await api<{ id: string; reference: string }>(
                "complaints",
                "POST",
                {
                  title: f.get("title"),
                  category: f.get("category"),
                  description: f.get("description"),
                  location: f.get("location"),
                  consent: f.get("consent") === "on",
                  idempotency_key: submissionKey.current,
                },
              );
              submissionKey.current = null;
              await open(d.id, "");
              router.push("/dashboard/complaints/?case=" + d.id);
            } catch (e) {
              setError((e as Error).message);
            } finally {
              setBusy(false);
            }
          }}
        >
          <h2>Submit a private complaint</h2>
          <p>
            Share only what is needed to understand the issue. Avoid medical
            records, identity numbers and other people’s personal information.
            Authorized caseworkers and platform oversight staff may review your
            complaint.
          </p>
          <label className="field">
            Title
            <input name="title" required minLength={5} maxLength={160} />
          </label>
          <label className="field">
            Category
            <select name="category" aria-label="Category" required>
              <option value="">Choose a category</option>
              {categories.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
            </select>
          </label>
          <label className="field">
            What happened?
            <textarea
              name="description"
              required
              minLength={20}
              maxLength={8000}
              rows={7}
            />
          </label>
          <label className="field">
            Affected area (optional)
            <input
              name="location"
              maxLength={200}
              placeholder="For example, Otukpo"
            />
          </label>
          <label className="checkbox-label">
            <input name="consent" type="checkbox" required />I understand how
            authorized staff will use these details to review my private
            complaint.
          </label>
          <p>
            <Link href="/privacy/">Read the privacy notice</Link>. Attachments
            are unavailable while private file handling is being prepared.
          </p>
          <button className="button" disabled={busy}>
            {busy ? "Submitting…" : "Submit privately"}
          </button>
        </form>
      ) : (
        <>
          <form
            className="form-card case-filters"
            onSubmit={(e) => {
              e.preventDefault();
              const f = new FormData(e.currentTarget);
              setFilters(
                Object.fromEntries(
                  Array.from(f.entries()).map(([k, v]) => [k, String(v)]),
                ),
              );
              setOffset(0);
            }}
          >
            <label className="field">
              Search title or reference
              <input name="q" maxLength={200} />
            </label>
            <label className="field">
              Status
              <select name="status">
                <option value="">All statuses</option>
                {caseStatuses.map((s) => (
                  <option key={s} value={s}>
                    {caseLabel(s)}
                  </option>
                ))}
              </select>
            </label>
            <label className="field">
              Category
              <select name="category">
                <option value="">All categories</option>
                {categories.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name}
                  </option>
                ))}
              </select>
            </label>
            {staff && (
              <label className="field">
                Priority
                <select name="priority">
                  <option value="">All priorities</option>
                  <option>normal</option>
                  <option>high</option>
                  <option>urgent</option>
                </select>
              </label>
            )}
            {superAdmin && (
              <label className="field">
                Location
                <input name="location" maxLength={200} />
              </label>
            )}
            {superAdmin && (
              <label className="field">
                Assigned administrator
                <select name="assigned_to">
                  <option value="">All administrators</option>
                  {admins
                    .filter((a) => a.role === "admin" && !a.suspended)
                    .map((a) => (
                      <option key={a.id} value={a.id}>
                        {a.name}
                      </option>
                    ))}
                </select>
              </label>
            )}
            {staff && (
              <label className="checkbox-label">
                <input type="checkbox" name="overdue" value="true" />
                Overdue cases only
              </label>
            )}
            <button className="button secondary">Apply filters</button>
          </form>
          {loadedFor === user.id && (
            <>
              <div className="record-list">
                {!items.length && (
                  <Empty title="No complaints here yet">
                    {staff
                      ? "Assigned cases will appear here when an authorized operator allocates them."
                      : "Your private complaints and their progress will appear here."}
                  </Empty>
                )}{" "}
                {items.map((c) => (
                  <article key={c.id}>
                    <span className="pill">{caseLabel(c.status)}</span>
                    <p className="eyebrow">{c.reference}</p>
                    <h2>{c.title}</h2>
                    <p>
                      {categories.find((x) => x.id === c.category)?.name ||
                        c.category}{" "}
                      · {c.location || "Area not supplied"}
                    </p>
                    <small>
                      Submitted {date(c.created_at)}
                      {staff ? " · Priority: " + c.priority : ""}
                    </small>
                    <button
                      className="button secondary"
                      onClick={() => {
                        setSelected(c.id);
                        setDetail(null);
                        if (!staff) open(c.id, "");
                      }}
                    >
                      View complaint
                    </button>
                  </article>
                ))}
              </div>
              <div className="workspace-nav">
                <button
                  className="button secondary"
                  disabled={offset === 0}
                  onClick={() => setOffset(Math.max(0, offset - 25))}
                >
                  Previous page
                </button>
                <span>Page {Math.floor(offset / 25) + 1}</span>
                <button
                  className="button secondary"
                  disabled={!hasMore}
                  onClick={() => setOffset(offset + 25)}
                >
                  Next page
                </button>
                <button className="button secondary" onClick={load}>
                  Refresh cases
                </button>
              </div>
            </>
          )}
          {selected && staff && (
            <form
              className="form-card"
              onSubmit={(e) => {
                e.preventDefault();
                open(selected, purpose);
              }}
            >
              <h2>Open a private case</h2>
              <label className="field">
                Reason for accessing this complaint
                <input
                  value={purpose}
                  onChange={(e) => setPurpose(e.target.value)}
                  minLength={15}
                  maxLength={500}
                  required
                  placeholder="For example, review an escalated handling decision"
                />
              </label>
              <button className="button">Open private case</button>
              <p>
                Your access and purpose are recorded in the protected audit log.
              </p>
            </form>
          )}
          {detail && loadedFor === user.id && (
            <section className="form-card" aria-label="Complaint details">
              <p className="eyebrow">{detail.complaint.reference}</p>
              <h2>{detail.complaint.title}</h2>
              <span className="pill">{caseLabel(detail.complaint.status)}</span>
              <p className="case-text">{detail.complaint.description}</p>
              <h3>Messages</h3>
              {!detail.messages.length && <p>No messages yet.</p>}
              <ol className="case-timeline">
                {detail.messages.map((m) => (
                  <li key={m.id}>
                    <strong>
                      {m.internal
                        ? "Internal staff note"
                        : m.from_staff
                          ? "Caseworker"
                          : "Complainant"}
                    </strong>
                    <small>{date(m.created_at)}</small>
                    <p className="case-text">{m.body}</p>
                  </li>
                ))}
              </ol>
              <form onSubmit={(e) => act(e, "messages")}>
                <label className="field">
                  {staff
                    ? "Response visible to the complainant"
                    : "Reply to your caseworker"}
                  <textarea
                    name="body"
                    required
                    minLength={2}
                    maxLength={4000}
                    rows={4}
                  />
                </label>
                <button className="button" disabled={busy}>
                  Send response
                </button>
              </form>
              {staff && (
                <>
                  <details>
                    <summary>Add an internal note</summary>
                    <form onSubmit={(e) => act(e, "notes")}>
                      <label className="field">
                        Internal note
                        <textarea
                          name="body"
                          required
                          minLength={2}
                          maxLength={4000}
                        />
                      </label>
                      <button className="button secondary" disabled={busy}>
                        Save internal note
                      </button>
                    </form>
                  </details>
                  <form onSubmit={(e) => act(e, "status")}>
                    <h3>Update case status</h3>
                    <label className="field">
                      Next status
                      <select name="status">
                        {caseStatuses
                          .filter((s) => s !== "ASSIGNED")
                          .map((s) => (
                            <option key={s} value={s}>
                              {caseLabel(s)}
                            </option>
                          ))}
                      </select>
                    </label>
                    <label className="field">
                      Reason visible to the complainant
                      <textarea
                        name="reason"
                        minLength={15}
                        maxLength={2000}
                        required
                      />
                    </label>
                    <button className="button secondary" disabled={busy}>
                      Record decision
                    </button>
                  </form>
                  {superAdmin && (
                    <form onSubmit={(e) => act(e, "assign")}>
                      <h3>Assign or reassign</h3>
                      <label className="field">
                        Administrator
                        <select
                          name="assigned_to"
                          aria-label="Administrator"
                          required
                        >
                          <option value="">Choose an administrator</option>
                          {admins
                            .filter((a) => a.role === "admin" && !a.suspended)
                            .map((a) => (
                              <option key={a.id} value={a.id}>
                                {a.name}
                              </option>
                            ))}
                        </select>
                      </label>
                      <label className="field">
                        Priority
                        <select name="priority">
                          <option>normal</option>
                          <option>high</option>
                          <option>urgent</option>
                        </select>
                      </label>
                      <label className="field">
                        Assignment reason
                        <textarea
                          name="reason"
                          required
                          minLength={15}
                          maxLength={2000}
                        />
                      </label>
                      <button className="button secondary" disabled={busy}>
                        Save assignment
                      </button>
                    </form>
                  )}
                </>
              )}
              <h3>Case history</h3>
              <div className="workspace-nav">
                <button
                  className="button secondary"
                  disabled={detail.activity_offset === 0}
                  onClick={() =>
                    open(
                      selected,
                      purpose,
                      Math.max(
                        0,
                        detail.activity_offset - detail.activity_limit,
                      ),
                    )
                  }
                >
                  Newer activity
                </button>
                <button
                  className="button secondary"
                  disabled={!detail.has_older_activity}
                  onClick={() =>
                    open(
                      selected,
                      purpose,
                      detail.activity_offset + detail.activity_limit,
                    )
                  }
                >
                  Earlier activity
                </button>
              </div>
              <ol className="case-timeline">
                {detail.history.map((h) => (
                  <li key={h.id}>
                    <strong>{caseLabel(h.status)}</strong>
                    <small>{date(h.created_at)}</small>
                    <p>{h.reason}</p>
                  </li>
                ))}
              </ol>
            </section>
          )}
        </>
      )}
    </div>
  );
}
