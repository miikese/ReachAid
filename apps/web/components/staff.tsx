"use client";
import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { api, date } from "@/lib/api";
import { useApp } from "./shell";
import { Notice, Empty } from "./services";
import { caseLabel } from "@/lib/complaints";

type RequestRow = {
  id: string;
  name: string;
  email: string;
  role: string;
  scope: Record<string, string>;
  reason: string;
  status: string;
  created_at: string;
  expires_at: string;
  requested_by: string;
  decisions: {
    reviewer: string;
    decision: string;
    reason: string;
    created_at: string;
  }[];
};
type StaffRow = {
  id: string;
  name: string;
  email: string;
  role: string;
  suspended: boolean;
  mfa_enabled: boolean;
  scope: Record<string, string>;
};
type ReviewRow = {
  id: string;
  type: string;
  status: string;
  risk: string;
  href: string;
  created_at: string;
};
type AuditRow = {
  id: string;
  action: string;
  reason: string;
  created_at: string;
};
type Seat = {
  seat: number;
  name: string;
  email: string;
  allocation: string;
  request_id: string | null;
};

export default function StaffWorkspace({ page }: { page: string }) {
  const { user } = useApp();
  const superAdmin = page.startsWith("super-admin"),
    create = page.endsWith("create") || page.endsWith("new");
  const section = page.includes("seats")
    ? "seats"
    : page.includes("audit")
      ? "audit"
      : page.includes("categories")
        ? "categories"
        : page.includes("admins")
          ? "admins"
          : page.includes("requests") && superAdmin
            ? "requests"
            : superAdmin
              ? "overview"
              : "account-requests";
  const [stats, setStats] = useState<Record<string, number> | null>(null),
    [staff, setStaff] = useState<StaffRow[]>([]),
    [requests, setRequests] = useState<RequestRow[]>([]),
    [reviews, setReviews] = useState<ReviewRow[]>([]),
    [auditRows, setAuditRows] = useState<AuditRow[]>([]),
    [seats, setSeats] = useState<Seat[]>([]),
    [categories, setCategories] = useState<
      { id: string; name: string; active: boolean }[]
    >([]);
  const [error, setError] = useState(""),
    [message, setMessage] = useState(""),
    [busy, setBusy] = useState(false),
    [offset, setOffset] = useState(0),
    [loadedFor, setLoadedFor] = useState("");
  const load = useCallback(async () => {
    if (!user) return;
    try {
      setError("");
      const pagination = "?limit=25&offset=" + offset;
      if (section === "overview") {
        setStats(await api<Record<string, number>>("super-admin/overview"));
        setAuditRows(
          (await api<{ items: AuditRow[] }>("super-admin/audit-logs?limit=8"))
            .items,
        );
      }
      if (section === "admins") {
        setStaff(
          (await api<{ items: StaffRow[] }>("super-admin/admins" + pagination))
            .items,
        );
        setRequests(
          (
            await api<{ items: RequestRow[] }>(
              "super-admin/account-requests" + pagination,
            )
          ).items,
        );
      }
      if (section === "account-requests")
        setRequests(
          (
            await api<{ items: RequestRow[] }>(
              "admin/account-requests/mine" + pagination,
            )
          ).items,
        );
      if (section === "requests")
        setReviews(
          (
            await api<{ items: ReviewRow[] }>(
              "super-admin/requests" + pagination,
            )
          ).items,
        );
      if (section === "audit")
        setAuditRows(
          (
            await api<{ items: AuditRow[] }>(
              "super-admin/audit-logs" + pagination,
            )
          ).items,
        );
      if (section === "seats") {
        setSeats((await api<{ items: Seat[] }>("super-admin/seats")).items);
        setRequests(
          (
            await api<{ items: RequestRow[] }>(
              "super-admin/account-requests" + pagination,
            )
          ).items,
        );
      }
      if (section === "categories")
        setCategories(
          (
            await api<{
              items: { id: string; name: string; active: boolean }[];
            }>("super-admin/complaint-categories")
          ).items,
        );
      setLoadedFor(user.id);
    } catch (e) {
      setError((e as Error).message);
    }
  }, [user, section, offset]);
  useEffect(() => {
    Promise.resolve().then(load);
  }, [load]);
  if (!user)
    return (
      <div className="container content-page">
        <h1>Platform administration</h1>
        <Link className="button" href="/login/?next=/super-admin/">
          Sign in securely
        </Link>
      </div>
    );
  if (
    (superAdmin && user.role !== "super_admin") ||
    (!superAdmin && !["admin", "super_admin"].includes(user.role))
  )
    return (
      <div className="container content-page">
        <h1>Restricted workspace</h1>
        <Notice error>
          Your approved role does not permit this workspace.
        </Notice>
      </div>
    );
  const send = async (
    e: React.FormEvent<HTMLFormElement>,
    path: string,
    data: unknown,
  ) => {
    e.preventDefault();
    setBusy(true);
    setError("");
    const form = e.currentTarget;
    try {
      setMessage((await api<{ message: string }>(path, "POST", data)).message);
      form.reset();
      await load();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  const proposal = (seat = false) => (
    <form
      className="form-card"
      onSubmit={(e) => {
        const f = new FormData(e.currentTarget);
        send(
          e,
          seat
            ? "super-admin/seat-requests"
            : superAdmin
              ? "super-admin/admin-invitations"
              : "admin/account-requests",
          {
            name: f.get("name"),
            email: f.get("email"),
            role: seat ? "super_admin" : f.get("role"),
            reason: f.get("reason"),
            scope: Object.fromEntries(
              ["location", "category", "purpose"]
                .filter((k) => f.get(k))
                .map((k) => [k, f.get(k)]),
            ),
          },
        );
      }}
    >
      <h2>
        {seat
          ? "Request a super-administrator appointment"
          : superAdmin
            ? "Invite an administrator or reviewer"
            : "Request a staff account"}
      </h2>
      <p>
        {seat
          ? "Pending appointments reserve a seat. Two independent super administrators must approve when two eligible operators exist. The sole owner can appoint the second operator through an audited transition."
          : "Approval is followed by an email invitation. Staff establish their own credentials, enroll an authenticator and accept the staff policy before privileges activate."}
      </p>
      <label className="field">
        Name
        <input name="name" required minLength={2} maxLength={80} />
      </label>
      <label className="field">
        Email
        <input name="email" type="email" required maxLength={254} />
      </label>
      {!seat && (
        <label className="field">
          Approved permission profile
          <select name="role">
            <option value="admin">
              Administrator — assigned private casework and operations
            </option>
            <option value="verification_officer">
              Verification officer — independent provider review
            </option>
            <option value="moderator">
              Moderator — community listing reports
            </option>
          </select>
        </label>
      )}
      <label className="field">
        Location scope (optional)
        <input
          name="location"
          maxLength={200}
          placeholder="For example, Otukpo"
        />
      </label>
      <label className="field">
        Complaint category scope (optional)
        <input
          name="category"
          maxLength={200}
          placeholder="For example, healthcare"
        />
      </label>
      <label className="field">
        Account purpose (optional)
        <input name="purpose" maxLength={200} />
      </label>
      <label className="field">
        Justification
        <textarea name="reason" required minLength={15} maxLength={2000} />
      </label>
      <button className="button" disabled={busy}>
        {seat
          ? "Reserve seat and request review"
          : superAdmin
            ? "Issue secure invitation"
            : "Submit for super-administrator review"}
      </button>
    </form>
  );
  const requestCards = (
    <div className="record-list">
      {requests.map((r) => (
        <article key={r.id}>
          <span className="pill">{caseLabel(r.status)}</span>
          <h3>{r.name}</h3>
          <p>
            {r.email} · {caseLabel(r.role)}
          </p>
          <p>{r.reason}</p>
          <p>
            Scope:{" "}
            {Object.values(r.scope || {}).join(" · ") || "Assigned work only"}
          </p>
          <small>
            Requested {date(r.created_at)} · Expires {date(r.expires_at)}
          </small>
          {r.decisions?.map((d, i) => (
            <p key={i}>
              <strong>{caseLabel(d.decision)}</strong> · {d.reason} ·{" "}
              {date(d.created_at)}
            </p>
          ))}
          {!superAdmin && r.status === "NEEDS_INFORMATION" && (
            <form
              onSubmit={(e) => {
                const f = new FormData(e.currentTarget);
                send(e, "admin/account-requests/" + r.id + "/clarification", {
                  reason: f.get("reason"),
                });
              }}
            >
              <label className="field">
                Requested clarification
                <textarea
                  name="reason"
                  required
                  minLength={15}
                  maxLength={2000}
                />
              </label>
              <button className="button secondary" disabled={busy}>
                Resubmit for review
              </button>
            </form>
          )}
          {superAdmin &&
            !["ACTIVE", "REJECTED", "REVOKED", "EXPIRED"].includes(
              r.status,
            ) && (
              <form
                onSubmit={(e) => {
                  const f = new FormData(e.currentTarget);
                  send(
                    e,
                    "super-admin/account-requests/" + r.id + "/decision",
                    { decision: f.get("decision"), reason: f.get("reason") },
                  );
                }}
              >
                <label className="field">
                  Review decision
                  <select name="decision">
                    <option value="APPROVED">Approve / countersign</option>
                    <option value="REJECTED">Reject</option>
                    <option value="NEEDS_INFORMATION">
                      Request clarification or modifications
                    </option>
                    <option value="REVOKED">
                      Revoke request or invitation
                    </option>
                  </select>
                </label>
                <label className="field">
                  Decision reason
                  <textarea
                    name="reason"
                    required
                    minLength={15}
                    maxLength={2000}
                  />
                </label>
                <button className="button secondary" disabled={busy}>
                  Record review
                </button>
              </form>
            )}
        </article>
      ))}
    </div>
  );
  return (
    <div className="container content-page">
      <p className="eyebrow">
        {superAdmin ? "SUPER ADMINISTRATOR" : "ADMINISTRATOR"}
      </p>
      <h1>
        {section === "overview"
          ? "Local care. Accountable oversight."
          : section === "seats"
            ? "Three seats. Shared responsibility."
            : section === "requests"
              ? "The review center."
              : section === "admins"
                ? "A trusted operations team."
                : section === "audit"
                  ? "Decisions, on record."
                  : section === "categories"
                    ? "Organize concerns clearly."
                    : "Build your support team."}
      </h1>
      <nav className="workspace-nav" aria-label="Staff administration">
        {superAdmin && (
          <>
            <Link href="/super-admin/">Overview</Link>
            <Link href="/super-admin/requests/">Review center</Link>
            <Link href="/super-admin/admins/">Staff accounts</Link>
            <Link href="/super-admin/admins/create/">Invite staff</Link>
            <Link href="/super-admin/seats/">Super-admin seats</Link>
            <Link href="/super-admin/complaints/">All complaints</Link>
            <Link href="/super-admin/categories/">Complaint categories</Link>
            <Link href="/super-admin/audit-logs/">Protected audit log</Link>
          </>
        )}
        <Link href="/admin/complaints/">Assigned complaints</Link>
        <Link href="/admin/account-requests/new/">Request staff</Link>
        <Link href="/admin/">Provider operations</Link>
        <Link href="/dashboard/security/">Account security</Link>
      </nav>
      {error && <Notice error>{error}</Notice>}
      {message && <Notice>{message}</Notice>}
      {loadedFor === user.id && (
        <>
          {stats && section === "overview" && (
            <div className="stats-grid">
              {Object.entries(stats).map(([k, v]) => (
                <article key={k}>
                  <strong>
                    {v}
                    {k === "super_admin_seats" ? " / 3" : ""}
                  </strong>
                  <span>{caseLabel(k)}</span>
                </article>
              ))}
            </div>
          )}
          {section === "admins" && !create && (
            <>
              <h2>Staff accounts</h2>
              <div className="table-scroll">
                <table>
                  <thead>
                    <tr>
                      <th>Name</th>
                      <th>Role</th>
                      <th>Access</th>
                      <th>Authenticator</th>
                      <th>Review access</th>
                    </tr>
                  </thead>
                  <tbody>
                    {staff.map((a) => (
                      <tr key={a.id}>
                        <td>
                          {a.name}
                          <br />
                          <small>{a.email}</small>
                        </td>
                        <td>{caseLabel(a.role)}</td>
                        <td>{a.suspended ? "Suspended" : "Active"}</td>
                        <td>{a.mfa_enabled ? "Enrolled" : "Not enrolled"}</td>
                        <td>
                          {a.id !== user.id && (
                            <details>
                              <summary>
                                {a.suspended ? "Reactivate" : "Suspend"}
                              </summary>
                              <form
                                onSubmit={(e) => {
                                  const f = new FormData(e.currentTarget);
                                  send(
                                    e,
                                    "super-admin/admins/" + a.id + "/status",
                                    {
                                      suspended: !a.suspended,
                                      reason: f.get("reason"),
                                    },
                                  );
                                }}
                              >
                                <label className="field">
                                  Reason
                                  <textarea
                                    name="reason"
                                    minLength={15}
                                    maxLength={2000}
                                    required
                                  />
                                </label>
                                <button
                                  className="button secondary"
                                  disabled={busy}
                                >
                                  Confirm access change
                                </button>
                              </form>
                            </details>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </>
          )}
          {(section === "admins" || section === "account-requests") &&
            create &&
            proposal()}
          {(section === "admins" || section === "account-requests") &&
            !create && (
              <>
                <h2>Account requests and invitations</h2>
                {!requests.length && (
                  <Empty title="No staff requests">
                    New proposals and invitation decisions will appear here.
                  </Empty>
                )}
                {requestCards}
              </>
            )}
          {section === "seats" && (
            <>
              <p>
                Active accounts and pending reservations share the same limit.
                Expired or revoked reservations release their seat. The last
                recoverable super administrator is protected.
              </p>
              <div className="record-list">
                {seats.map((s) => (
                  <article key={s.seat}>
                    <span className="pill">{s.allocation}</span>
                    <h2>
                      Seat {s.seat}: {s.name}
                    </h2>
                    <p>{s.email}</p>
                  </article>
                ))}
              </div>
              {proposal(true)}
              <h2>Appointment reviews</h2>
              {requestCards}
            </>
          )}
          {section === "requests" && (
            <>
              <p>
                Each review keeps its own authority, conflict and evidence
                checks. Opening the review center does not grant access to
                unrelated private records.
              </p>
              <div className="record-list">
                {reviews.map((r) => (
                  <article key={r.type + r.id}>
                    <span className="pill">{caseLabel(r.status)}</span>
                    <h2>{caseLabel(r.type)}</h2>
                    <p>
                      {r.risk} risk · {date(r.created_at)}
                    </p>
                    <Link className="button secondary" href={r.href}>
                      Open authorized review
                    </Link>
                  </article>
                ))}
              </div>
            </>
          )}
          {section === "categories" && (
            <>
              <div className="record-list">
                {categories.map((c) => (
                  <article key={c.id}>
                    <h3>{c.name}</h3>
                    <p>
                      {c.id} · {c.active ? "Active" : "Inactive"}
                    </p>
                  </article>
                ))}
              </div>
              <form
                className="form-card"
                onSubmit={(e) => {
                  const f = new FormData(e.currentTarget);
                  send(e, "super-admin/complaint-categories", {
                    id: f.get("id"),
                    name: f.get("name"),
                    active: f.get("active") === "on",
                  });
                }}
              >
                <h2>Add or update a category</h2>
                <label className="field">
                  Category ID
                  <input name="id" minLength={2} maxLength={50} required />
                </label>
                <label className="field">
                  Display name
                  <input name="name" minLength={2} maxLength={100} required />
                </label>
                <label className="checkbox-label">
                  <input name="active" type="checkbox" defaultChecked />
                  Available for new complaints
                </label>
                <button className="button" disabled={busy}>
                  Save category
                </button>
              </form>
            </>
          )}
          {(section === "overview" || section === "audit") && (
            <section className="form-card">
              <h2>
                {section === "overview"
                  ? "Recent privileged activity"
                  : "Protected audit history"}
              </h2>
              <ol className="case-timeline">
                {auditRows.map((a) => (
                  <li key={a.id}>
                    <strong>{a.action}</strong>
                    <small>{date(a.created_at)}</small>
                    <p>{a.reason}</p>
                  </li>
                ))}
              </ol>
            </section>
          )}
          {section !== "overview" && !create && (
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
                onClick={() => setOffset(offset + 25)}
              >
                Next page
              </button>
              <button className="button secondary" onClick={load}>
                Refresh
              </button>
            </div>
          )}
        </>
      )}
    </div>
  );
}

export function StaffActivation() {
  const { user, refresh } = useApp(),
    router = useRouter();
  const [requests, setRequests] = useState<RequestRow[]>([]),
    [error, setError] = useState(""),
    [busy, setBusy] = useState(false);
  useEffect(() => {
    if (user)
      api<{ items: RequestRow[] }>("users/me/staff-invitations")
        .then((d) => setRequests(d.items))
        .catch((e) => setError(e.message));
  }, [user]);
  if (!user || !requests.length) return null;
  return (
    <section className="form-card">
      <h2>Your approved staff invitation</h2>
      <p>
        Finish authenticator setup and confirm your current password above.
        Activating the approved role will sign you out so the next session uses
        your new permissions.
      </p>
      {error && <Notice error>{error}</Notice>}
      {requests.map((r) => (
        <div key={r.id}>
          <p>
            {caseLabel(r.role)} · {Object.values(r.scope || {}).join(" · ")}
          </p>
          <button
            className="button"
            disabled={busy}
            onClick={async () => {
              setBusy(true);
              try {
                await api(
                  "users/me/staff-invitations/" + r.id + "/activate",
                  "POST",
                  {},
                );
                await refresh();
                router.push("/login/");
              } catch (e) {
                setError((e as Error).message);
              } finally {
                setBusy(false);
              }
            }}
          >
            Activate approved staff access
          </button>
        </div>
      ))}
    </section>
  );
}

export function StaffInvitation() {
  const { user, refresh } = useApp(),
    router = useRouter();
  const [token, setToken] = useState(""),
    [error, setError] = useState(""),
    [message, setMessage] = useState(""),
    [busy, setBusy] = useState(false);
  useEffect(() => {
    Promise.resolve().then(() => {
      setToken(
        new URLSearchParams(location.hash.slice(1)).get("token") ||
          new URLSearchParams(location.search).get("token") ||
          "",
      );
      history.replaceState(null, "", location.pathname);
    });
  }, []);
  return (
    <div className="container content-page">
      <p className="eyebrow">YOUR STAFF INVITATION</p>
      <h1>A role with responsibility.</h1>
      <p>
        Your invitation verifies the email it was sent to. Staff privileges
        activate only after approval, authenticator enrollment and acceptance of
        the staff privacy and conduct policy.
      </p>
      {error && <Notice error>{error}</Notice>}
      {message && <Notice>{message}</Notice>}
      {!user && (
        <Notice>
          If you already have a ReachAid account,{" "}
          <Link href="/login/?next=/staff-invitation/">sign in</Link> first,
          then reopen the invitation from your email. Your existing password
          will be preserved.
        </Notice>
      )}
      <form
        className="form-card"
        onSubmit={async (e) => {
          e.preventDefault();
          setBusy(true);
          setError("");
          const f = new FormData(e.currentTarget);
          try {
            const d = await api<{ message: string }>(
              "auth/staff-invitations/claim",
              "POST",
              {
                token,
                policy: f.get("policy") === "on",
                ...(!user ? { password: f.get("password") } : {}),
              },
            );
            setMessage(d.message);
            await refresh();
            router.push("/dashboard/security/");
          } catch (e) {
            setError((e as Error).message);
          } finally {
            setBusy(false);
          }
        }}
      >
        {!user && (
          <label className="field">
            Choose a password for a new account
            <input
              name="password"
              type="password"
              autoComplete="new-password"
              required
              minLength={16}
              maxLength={128}
            />
          </label>
        )}
        <details>
          <summary>Read the staff privacy and conduct policy</summary>
          <p>
            Use ReachAid staff access only for work you are assigned or an
            explicitly authorized oversight purpose. Keep complaints, evidence
            and identifying details confidential. Do not disclose private
            information to providers or other people without an approved
            disclosure workflow. Record accurate decisions, avoid conflicts of
            interest, never approve your own access, protect your authenticator
            and report suspected misuse to the platform owner. Your privileged
            access and actions are audited. Follow the operator’s approved
            retention and incident procedures.
          </p>
        </details>
        <label className="checkbox-label">
          <input name="policy" type="checkbox" required />I accept the staff
          privacy and conduct policy and will use my approved access only for
          its authorized purpose.
        </label>
        <button className="button" disabled={busy || !token}>
          Accept invitation
        </button>
      </form>
      <StaffActivation />
    </div>
  );
}

export function Notifications() {
  const { user } = useApp();
  const [items, setItems] = useState<
      {
        id: string;
        kind: string;
        href: string;
        read_at: string | null;
        created_at: string;
      }[]
    >([]),
    [error, setError] = useState(""),
    [offset, setOffset] = useState(0),
    [loadedFor, setLoadedFor] = useState("");
  const load = useCallback(async () => {
    if (user)
      try {
        setItems(
          (
            await api<{ items: typeof items }>(
              "users/me/notifications?limit=25&offset=" + offset,
            )
          ).items,
        );
        setLoadedFor(user.id);
      } catch (e) {
        setError((e as Error).message);
      }
  }, [user, offset]);
  useEffect(() => {
    Promise.resolve().then(load);
  }, [load]);
  return (
    <div className="container content-page">
      <p className="eyebrow">YOUR ACCOUNT</p>
      <h1>Your updates.</h1>
      <nav className="workspace-nav">
        <Link href="/dashboard/">Account</Link>
        <Link href="/dashboard/complaints/">My complaints</Link>
      </nav>
      {error && <Notice error>{error}</Notice>}
      {!user ? (
        <Link href="/login/">Sign in to see updates</Link>
      ) : (
        loadedFor === user.id && (
          <>
            <div className="record-list">
              {!items.length && (
                <Empty title="You’re all caught up">
                  Case and staff updates will appear here.
                </Empty>
              )}
              {items.map((n) => (
                <article key={n.id}>
                  <span className="pill">{n.read_at ? "Read" : "New"}</span>
                  <h2>{caseLabel(n.kind)}</h2>
                  <p>{date(n.created_at)}</p>
                  <Link
                    className="button secondary"
                    href={n.href}
                    onClick={() => {
                      api(
                        "users/me/notifications/" + n.id + "/read",
                        "POST",
                        {},
                      ).catch(() => {});
                    }}
                  >
                    Review update
                  </Link>
                </article>
              ))}
            </div>
            <div className="workspace-nav">
              <button
                className="button secondary"
                disabled={!offset}
                onClick={() => setOffset(Math.max(0, offset - 25))}
              >
                Previous
              </button>
              <button
                className="button secondary"
                disabled={items.length < 25}
                onClick={() => setOffset(offset + 25)}
              >
                Next
              </button>
            </div>
          </>
        )
      )}
    </div>
  );
}
