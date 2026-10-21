"use client";
import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import {
  ShieldCheck,
  ArrowRight,
  Plus,
  Check,
  ClipboardCheck,
  Building2,
  ArrowUpRight,
} from "lucide-react";
import { api, date, type Service, type Category } from "@/lib/api";
import { useApp } from "./shell";
import { Notice, Empty, TrustBadge } from "./services";
import { Claims, ServiceEdit } from "./provider-tools";
import Appeals from "./appeals";
import Team from "./team";
import ListingSafety from "./listing-safety";
import Operations from "./operations";
type RecordRow = Record<string, string>;
export function Provider() {
  const { user, config } = useApp();
  const [orgs, setOrgs] = useState<RecordRow[]>([]),
    [services, setServices] = useState<Service[]>([]),
    [requests, setRequests] = useState<RecordRow[]>([]),
    [claims, setClaims] = useState<RecordRow[]>([]),
    [changes, setChanges] = useState<RecordRow[]>([]),
    [categories, setCategories] = useState<Category[]>([]),
    [message, setMessage] = useState(""),
    [error, setError] = useState(""),
    [tab, setTab] = useState("overview");
  const load = useCallback(async () => {
    try {
      const [o, s, v, c, cl, ch] = await Promise.all([
        api<{ items: RecordRow[] }>("provider/organizations"),
        api<{ items: Service[] }>("provider/services"),
        api<{ items: RecordRow[] }>("provider/verification-requests"),
        api<{ items: Category[] }>("categories"),
        api<{ items: RecordRow[] }>("provider/claims"),
        api<{ items: RecordRow[] }>("provider/change-requests"),
      ]);
      setOrgs(o.items);
      setServices(s.items);
      setRequests(v.items);
      setCategories(c.items);
      setClaims(cl.items);
      setChanges(ch.items);
    } catch (e) {
      setError((e as Error).message);
    }
  }, []);
  useEffect(() => {
    if (user) Promise.resolve().then(load);
  }, [user, load]);
  useEffect(() => {
    if (new URLSearchParams(location.search).has("invitation"))
      Promise.resolve().then(() => setTab("team"));
  }, []);
  const editableOrgs = orgs.filter(
    (o) => o.role === "owner" || o.role === "editor",
  );
  const editableServices = services.filter((s) =>
    editableOrgs.some((o) => o.id === s.organization_id),
  );
  if (!user)
    return (
      <div className="container content-page">
        <p className="eyebrow">FOR ORGANIZATIONS</p>
        <h1>Make useful information easier to find.</h1>
        <p>
          Create an account to submit your organization and services for review.
        </p>
        <Link className="button" href="/login/?next=/provider/">
          Sign in to your workspace <ArrowRight size={16} />
        </Link>
      </div>
    );
  const submit = async (
    e: React.FormEvent<HTMLFormElement>,
    path: string,
    fields: Record<string, unknown>,
  ) => {
    e.preventDefault();
    setError("");
    setMessage("");
    try {
      const d = await api<{ message: string }>(path, "POST", fields);
      setMessage(d.message);
      await await load();
    } catch (e) {
      setError((e as Error).message);
    }
  };
  return (
    <div className="container content-page">
      <p className="eyebrow">ORGANIZATION WORKSPACE</p>
      <h1>Your services. A clearer connection.</h1>
      <p>
        Draft information stays private until it has been independently
        reviewed.
      </p>
      <div
        className="workspace-nav"
        role="group"
        aria-label="Organization sections"
      >
        {[
          "overview",
          "organization",
          "claims",
          "team",
          "services",
          "verification",
        ].map((t) => (
          <button key={t} aria-pressed={tab === t} onClick={() => setTab(t)}>
            {t[0].toUpperCase() + t.slice(1)}
          </button>
        ))}
      </div>
      {!user.email_verified && (
        <Notice>
          Your email must be verified before representing an organization.{" "}
          {config?.mail_delivery === "capture"
            ? "The development operator can retrieve your confirmation link from private mail capture."
            : "Check your inbox for a confirmation link."}{" "}
          <Link href="/dashboard/security/">Manage email confirmation</Link>.
        </Notice>
      )}
      {error && <Notice error>{error}</Notice>}
      {message && <Notice>{message}</Notice>}
      {tab === "overview" && (
        <>
          <div className="stats-grid">
            <article>
              <Building2 />
              <strong>{orgs.length}</strong>
              <span>Your organizations</span>
            </article>
            <article>
              <ClipboardCheck />
              <strong>{services.length}</strong>
              <span>Service drafts & listings</span>
            </article>
            <article>
              <ShieldCheck />
              <strong>
                {requests.filter((r) => r.status === "submitted").length}
              </strong>
              <span>Pending reviews</span>
            </article>
          </div>
          <div className="editorial-panel">
            <h2>Accuracy begins with the details.</h2>
            <p>
              Add your organization, create a service draft, and submit a public
              evidence reference. Ownership does not establish verification.
            </p>
            <button
              className="button"
              onClick={() => setTab(orgs.length ? "services" : "organization")}
            >
              Continue setup <ArrowRight size={16} />
            </button>
          </div>
        </>
      )}
      {tab === "team" && <Team organizations={orgs} reload={load} />}
      {tab === "claims" && <Claims rows={claims} reload={load} />}
      {tab === "organization" && (
        <>
          <div className="record-list">
            {orgs.map((o) => (
              <article key={o.id}>
                <span className="pill">{o.publication_status}</span>
                <h2>{o.name}</h2>
                <p>{o.description}</p>
                <small>Your role: {o.role}</small>
              </article>
            ))}
          </div>
          <form
            className="form-card"
            onSubmit={(e) => {
              const f = new FormData(e.currentTarget);
              submit(e, "provider/organizations", {
                name: f.get("name"),
                description: f.get("description"),
                website: f.get("website"),
                facility_identifier: f.get("facility_identifier"),
                facility_category: f.get("facility_category"),
                ownership_type: f.get("ownership_type"),
              });
            }}
          >
            <h2>Submit your organization</h2>
            <p>
              For a new directory entry. Claims to an existing organization
              require an operator’s independent ownership review; creating a
              duplicate does not transfer access.
            </p>
            <label className="field">
              Organization name
              <input name="name" required minLength={3} maxLength={160} />
            </label>
            <label className="field">
              What does your organization do?
              <textarea
                name="description"
                required
                minLength={10}
                maxLength={2000}
              />
            </label>
            <label className="field">
              Official HTTPS website (optional)
              <input name="website" type="url" pattern="https://.*" />
            </label>
            <label className="field">
              Public facility identifier (if available)
              <input name="facility_identifier" maxLength={100} />
            </label>
            <label className="field">
              Facility category
              <select name="facility_category">
                <option value="unspecified">Not yet classified</option>
                <option>Hospital</option>
                <option>Primary health centre</option>
                <option>Clinic</option>
                <option>Laboratory</option>
                <option>Pharmacy</option>
              </select>
            </label>
            <label className="field">
              Facility ownership
              <select name="ownership_type">
                <option value="unknown">Not confirmed</option>
                <option value="public">Public</option>
                <option value="private">Private</option>
                <option value="nonprofit">Nonprofit</option>
              </select>
            </label>
            <button className="button" disabled={!user.email_verified}>
              Create private draft <Plus size={16} />
            </button>
          </form>
        </>
      )}
      {tab === "services" && (
        <>
          <div className="record-list">
            {services.map((s) => (
              <article key={s.id}>
                <TrustBadge status={s.trust_status} />
                <h3>{s.name}</h3>
                <p>{s.description}</p>
                <small>Reference: {s.id}</small>
                {editableOrgs.some((o) => o.id === s.organization_id) && (
                  <ServiceEdit service={s} reload={load} />
                )}
              </article>
            ))}
          </div>
          {editableOrgs.length ? (
            <form
              className="form-card"
              onSubmit={(e) => {
                const f = new FormData(e.currentTarget);
                submit(e, "provider/services", {
                  organization_id: f.get("organization_id"),
                  name: f.get("name"),
                  description: f.get("description"),
                  category: f.get("category"),
                  country: "NG",
                  state: f.get("state"),
                  city: f.get("city"),
                  address: f.get("address"),
                  website: f.get("website") || "",
                  phone: "",
                  cost: "unknown",
                  accessibility: [],
                  hours: {},
                });
              }}
            >
              <h2>Add a service draft</h2>
              <label className="field">
                Organization
                <select name="organization_id">
                  {editableOrgs.map((o) => (
                    <option key={o.id} value={o.id}>
                      {o.name}
                    </option>
                  ))}
                </select>
              </label>
              <label className="field">
                Service name
                <input name="name" required minLength={3} maxLength={160} />
              </label>
              <label className="field">
                Service description
                <textarea
                  name="description"
                  required
                  minLength={15}
                  maxLength={3000}
                />
              </label>
              <label className="field">
                Category
                <select name="category">
                  {categories.map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.name}
                    </option>
                  ))}
                </select>
              </label>
              <div className="field-row">
                <label className="field">
                  State
                  <input
                    name="state"
                    defaultValue="Benue"
                    required
                    minLength={2}
                    maxLength={100}
                  />
                </label>
                <label className="field">
                  City
                  <input
                    name="city"
                    defaultValue="Otukpo"
                    required
                    minLength={2}
                    maxLength={100}
                  />
                </label>
              </div>
              <label className="field">
                Safe public address (optional)
                <input name="address" maxLength={300} />
                <small>
                  Never include a protected shelter or private residential
                  location.
                </small>
              </label>
              <label className="field">
                Official HTTPS website (optional)
                <input type="url" pattern="https://.*" name="website" />
              </label>
              <button className="button">
                Save service draft <Plus size={16} />
              </button>
            </form>
          ) : (
            <Empty title="Start with your organization.">
              Create an organization draft before adding the services it
              provides.
            </Empty>
          )}
        </>
      )}
      {tab === "services" && changes.length > 0 && (
        <div className="record-list">
          <h2>Proposed update decisions</h2>
          {changes.map((c) => (
            <article key={c.id}>
              <h3>{c.name}</h3>
              <span className="pill">{c.status}</span>
              <p>{c.decision_reason || "Awaiting independent review."}</p>
            </article>
          ))}
        </div>
      )}
      {tab === "verification" && (
        <>
          <Appeals requests={requests} />
          <div className="record-list">
            {requests.map((v) => (
              <article key={v.id}>
                <span className="pill">{v.status}</span>
                <h3>{v.name}</h3>
                <p>
                  {v.decision_reason || "Awaiting an independent reviewer."}
                </p>
              </article>
            ))}
          </div>
          {editableServices.length ? (
            <form
              className="form-card"
              onSubmit={(e) => {
                const f = new FormData(e.currentTarget);
                submit(e, "provider/verification-requests", {
                  service_id: f.get("service_id"),
                  source_category: f.get("source_category"),
                  evidence_url: f.get("evidence_url"),
                  private_note: f.get("private_note"),
                });
              }}
            >
              <h2>Request independent verification</h2>
              <label className="field">
                Service
                <select name="service_id">
                  {editableServices.map((s) => (
                    <option key={s.id} value={s.id}>
                      {s.name}
                    </option>
                  ))}
                </select>
              </label>
              <label className="field">
                Evidence source category
                <select name="source_category">
                  <option>Official organization website</option>
                  <option>Public operating licence register</option>
                  <option>Independent public record</option>
                </select>
              </label>
              <label className="field">
                Public evidence URL
                <input
                  name="evidence_url"
                  required
                  type="url"
                  pattern="https://.*"
                />
              </label>
              <label className="field">
                Private review note
                <textarea
                  name="private_note"
                  required
                  minLength={15}
                  maxLength={2000}
                />
                <small>
                  Describe what the reference supports. Do not submit IDs,
                  patient data or confidential documents.
                </small>
              </label>
              <button className="button">
                Submit for independent review <ArrowRight size={16} />
              </button>
            </form>
          ) : (
            <Empty title="Add a service draft first.">
              Verification reviews evidence for a specific service and
              organization.
            </Empty>
          )}
        </>
      )}
    </div>
  );
}
export function Admin({ page }: { page: string }) {
  const { user } = useApp();
  const [rows, setRows] = useState<RecordRow[]>([]),
    [stats, setStats] = useState<Record<string, number> | null>(null),
    [error, setError] = useState(""),
    [message, setMessage] = useState("");
  const section = page.includes("listings")
    ? "listings"
    : page.includes("appeals")
      ? "appeals"
      : page.includes("transfers")
        ? "transfers"
        : page.includes("claims")
          ? "claims"
          : page.includes("changes")
            ? "changes"
            : page.includes("operations")
              ? "operations"
              : page.includes("verification")
                ? "verifications"
                : page.includes("moderation")
                  ? "moderation"
                  : page.includes("audit")
                    ? "audit"
                    : page.includes("users")
                      ? "users"
                      : "overview";
  const load = useCallback(async () => {
    if (!user) return;
    try {
      setError("");
      setStats(null);
      setRows([]);
      if (section === "operations" || section === "listings") return;
      if (section === "overview") {
        setStats(await api<Record<string, number>>("admin/overview"));
        setRows([]);
      } else {
        const endpoint = {
          appeals: "appeals",
          transfers: "transfers",
          claims: "claims",
          changes: "change-requests",
          verifications: "verification-requests",
          moderation: "listing-reports",
          audit: "audit-logs",
          users: "users",
        }[section];
        const d = await api<{ items: RecordRow[] }>("admin/" + endpoint);
        setRows(d.items);
      }
    } catch (e) {
      setError((e as Error).message);
    }
  }, [section, user]);
  useEffect(() => {
    Promise.resolve().then(load);
  }, [load]);
  if (!user)
    return (
      <div className="container content-page">
        <h1>Operator sign-in.</h1>
        <p>Administration is restricted to approved accounts.</p>
        <Link className="button" href="/login/?next=/admin/">
          Sign in securely <ArrowRight size={16} />
        </Link>
      </div>
    );
  const decision = async (e: React.FormEvent<HTMLFormElement>, id: string) => {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    try {
      const path =
        section !== "moderation"
          ? {
              verifications: "verification-requests",
              appeals: "appeals",
              transfers: "transfers",
              claims: "claims",
              changes: "change-requests",
            }[
              section as
                | "verifications"
                | "claims"
                | "changes"
                | "transfers"
                | "appeals"
            ] +
            "/" +
            id +
            "/decision"
          : "listing-reports/" + id + "/resolution";
      await api(
        "admin/" + path,
        "POST",
        section !== "moderation"
          ? {
              decision: f.get("decision"),
              reason: f.get("reason"),
              independently_checked: f.get("checked") === "on",
              ...(section === "verifications"
                ? {
                    confirmed_fields: f.getAll("confirmed_fields"),
                    ...(f.get("contact_checked_at")
                      ? {
                          contact_checked_at: new Date(
                            String(f.get("contact_checked_at")),
                          ).toISOString(),
                        }
                      : {}),
                  }
                : {}),
            }
          : { status: f.get("decision"), reason: f.get("reason") },
      );
      setMessage("Review decision saved with an audit record.");
      load();
    } catch (e) {
      setError((e as Error).message);
    }
  };
  return (
    <div className="container content-page">
      <p className="eyebrow">
        REACHAID OPERATIONS · {user.role.replaceAll("_", " ")}
      </p>
      <h1>
        Careful information.
        <br />
        Accountable decisions.
      </h1>
      <nav className="workspace-nav" aria-label="Administration">
        {user.role === "super_admin" && <Link href="/super-admin/">Super administrator</Link>}
        <Link href="/admin/complaints/">Assigned complaints</Link>
        <Link href="/admin/account-requests/">Staff requests</Link>
        <Link href="/admin/">Overview</Link>
        <Link href="/admin/verifications/">Verifications</Link>
        <Link href="/admin/claims/">Ownership claims</Link>
        <Link href="/admin/changes/">Service updates</Link>
        <Link href="/admin/transfers/">Ownership transfers</Link>
        <Link href="/admin/appeals/">Verification appeals</Link>
        <Link href="/admin/operations/">Operational health</Link>
        <Link href="/dashboard/security/">Account security</Link>
        <Link href="/admin/moderation/">Community Signal</Link>
        <Link href="/admin/listings/">Listing safety</Link>
        <Link href="/admin/users/">Accounts</Link>
        <Link href="/admin/analytics/">Needs Radar</Link>
        <Link href="/admin/audit-logs/">Audit log</Link>
      </nav>
      {error && <Notice error>{error}</Notice>}
      {message && <Notice>{message}</Notice>}
      {section === "operations" && <Operations />}
      {section === "listings" && <ListingSafety />}
      {stats && (
        <>
          <div className="stats-grid">
            {[
              ["total", "Directory records"],
              ["verified", "Current verification"],
              ["pending", "Awaiting verification"],
              ["reports", "Open reports"],
            ].map(([key, title]) => (
              <article key={key}>
                <strong>{stats[key]}</strong>
                <span>{title}</span>
              </article>
            ))}
          </div>
          <div className="editorial-panel">
            <p className="eyebrow">NEEDS RADAR · PRELIMINARY</p>
            <h2>Make the gaps visible. Keep people private.</h2>
            <p>
              Area/category breakdowns require at least 5 published records per
              group. Small groups are suppressed. Directory coverage describes
              recorded services; it does not measure unmet population need.
            </p>
            <p>{stats.stale} listings are due for reconfirmation.</p>
          </div>
        </>
      )}
      {rows.length ? (
        <div className="record-list">
          {rows.map((row) => (
            <article key={row.id}>
              <span className="pill">
                {row.status || row.role || row.action}
              </span>
              <h2>{row.name || row.email || row.action}</h2>
              <p>{row.description || row.reason || ""}</p>
              {row.created_at && <small>{date(row.created_at)}</small>}
              {section === "changes" && (
                <div className="private-evidence">
                  <strong>Proposed information</strong>
                  <pre
                    style={{ whiteSpace: "pre-wrap", overflowWrap: "anywhere" }}
                  >
                    {Object.entries(
                      (row.proposed || {}) as unknown as Record<
                        string,
                        unknown
                      >,
                    )
                      .filter(([key]) => key.toLowerCase() !== "version")
                      .map(
                        ([key, value]) =>
                          `${key.replaceAll("_", " ")}: ${
                            value && typeof value === "object"
                              ? Object.entries(value)
                                  .map(([k, v]) => `${k}: ${v}`)
                                  .join(", ")
                              : String(value)
                          }\n`,
                      )
                      .join("")}
                  </pre>
                </div>
              )}
              {(section === "verifications" ||
                section === "claims" ||
                section === "appeals") && (
                <div className="private-evidence">
                  <strong>Restricted verification evidence</strong>
                  <p>{row.source_category}</p>
                  <p>{row.private_note}</p>
                  <a
                    className="text-link"
                    href={row.evidence_url}
                    target="_blank"
                    rel="noreferrer"
                  >
                    Open evidence reference <ArrowUpRight size={14} />
                  </a>
                </div>
              )}
              {(([
                "verifications",
                "claims",
                "changes",
                "transfers",
                "appeals",
              ].includes(section) &&
                row.status === "submitted") ||
                (section === "moderation" &&
                  !["resolved", "rejected", "duplicate"].includes(
                    row.status,
                  ))) && (
                <div>
                  {section === "verifications" && (
                    <button
                      className="button secondary"
                      onClick={async () => {
                        try {
                          await api(
                            "admin/verification-requests/" +
                              row.id +
                              "/assignment",
                            "POST",
                            { reviewer_id: user.id },
                          );
                          setMessage("This review is assigned to you.");
                          await load();
                        } catch (e) {
                          setError((e as Error).message);
                        }
                      }}
                    >
                      Assign this review to me
                    </button>
                  )}
                  <form
                    className="review-form"
                    onSubmit={(e) => decision(e, row.id)}
                  >
                    <label className="field">
                      Decision
                      <select name="decision">
                        {(section !== "moderation"
                          ? [
                              ["needs-information", "Request more information"],
                              [
                                "approved",
                                "Approve independently verified information",
                              ],
                              ["rejected", "Reject application"],
                            ]
                          : [
                              ["triaged", "Triage"],
                              ["under-review", "Under review"],
                              ["resolved", "Resolve"],
                              ["rejected", "Reject"],
                              ["duplicate", "Mark duplicate"],
                            ]
                        ).map(([id, label]) => (
                          <option key={id} value={id}>
                            {label}
                          </option>
                        ))}
                      </select>
                    </label>
                    <label className="field">
                      Documented reason
                      <textarea
                        name="reason"
                        minLength={15}
                        maxLength={2000}
                        required
                      />
                    </label>
                    {[
                      "verifications",
                      "claims",
                      "changes",
                      "transfers",
                      "appeals",
                    ].includes(section) && (
                      <label className="checkbox-label">
                        <input type="checkbox" name="checked" />I independently
                        checked the evidence and am not associated with this
                        organization.
                      </label>
                    )}
                    {section === "verifications" && (
                      <fieldset>
                        <legend>Fields independently confirmed</legend>
                        {[
                          "identity",
                          "contact",
                          "hours",
                          "services",
                          "accessibility",
                          "availability",
                          "fees",
                        ].map((field) => (
                          <label className="checkbox-label" key={field}>
                            <input
                              type="checkbox"
                              name="confirmed_fields"
                              value={field}
                              defaultChecked={field === "services"}
                            />
                            {field}
                          </label>
                        ))}
                        <label className="field">
                          Date and time contacted (required for contact or
                          availability)
                          <input
                            name="contact_checked_at"
                            type="datetime-local"
                          />
                        </label>
                      </fieldset>
                    )}
                    <button className="button">
                      Record decision <Check size={16} />
                    </button>
                  </form>
                </div>
              )}
              {section === "users" && (
                <p>
                  {row.email} · {row.role}
                </p>
              )}
              {row.new_state && (
                <small>
                  {row.previous_state} → {row.new_state}
                </small>
              )}
            </article>
          ))}
        </div>
      ) : (
        !stats &&
        section !== "operations" &&
        section !== "listings" &&
        !error && (
          <Empty title="No records in this queue.">
            New records will appear when eligible submissions are made.
          </Empty>
        )
      )}
    </div>
  );
}
