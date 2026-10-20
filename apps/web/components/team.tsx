"use client";
import { useCallback, useEffect, useState } from "react";
import { api } from "@/lib/api";
import { Notice, Empty } from "./services";
type Row = Record<string, string>;
export default function Team({
  organizations,
  reload,
}: {
  organizations: Row[];
  reload: () => Promise<void>;
}) {
  const [org, setOrg] = useState(
      organizations.find((o) => o.role === "owner")?.id || "",
    ),
    [members, setMembers] = useState<Row[]>([]),
    [invitations, setInvitations] = useState<Row[]>([]),
    [transfers, setTransfers] = useState<
      (Row & { requires_your_consent: boolean })[]
    >([]),
    [message, setMessage] = useState(""),
    [error, setError] = useState(""),
    [invitation, setInvitation] = useState("");
  const load = useCallback(async () => {
    const t = await api<{
      items: (Row & { requires_your_consent: boolean })[];
    }>("provider/transfers");
    setTransfers(t.items);
    if (org) {
      const m = await api<{ items: Row[] }>(
        "provider/team?organization_id=" + org,
      );
      setMembers(m.items);
      const invitations = await api<{ items: Row[] }>(
        "provider/invitations?organization_id=" + org,
      );
      setInvitations(invitations.items);
    }
  }, [org]);
  useEffect(() => {
    Promise.resolve()
      .then(load)
      .catch((e) => setError(e.message));
  }, [load]);
  useEffect(() => {
    Promise.resolve().then(() =>
      setInvitation(
        new URLSearchParams(location.search).get("invitation") || "",
      ),
    );
  }, []);
  async function action(endpoint: string, data: unknown) {
    setError("");
    try {
      const d = await api<{ message: string }>(endpoint, "POST", data);
      setMessage(d.message);
      await load();
      return true;
    } catch (e) {
      setError((e as Error).message);
      return false;
    }
  }
  return (
    <>
      {error && <Notice error>{error}</Notice>}
      {message && <Notice>{message}</Notice>}
      {invitation && (
        <section className="form-card">
          <h2>Join your organization team</h2>
          <p>
            Accept only if you recognize this organization invitation. Sign in
            with the account that received it.
          </p>
          <button
            className="button"
            onClick={async () => {
              if (
                await action("provider/invitations/accept", {
                  token: invitation,
                })
              ) {
                setInvitation("");
                await reload();
                history.replaceState(null, "", location.pathname);
              }
            }}
          >
            Accept team invitation
          </button>
        </section>
      )}
      <section className="form-card">
        <h2>Organization team</h2>
        <label className="field">
          Organization you own
          <select
            value={org}
            onChange={(e) => {
              setOrg(e.target.value);
              setError("");
            }}
          >
            <option value="">Choose an organization</option>
            {organizations
              .filter((o) => o.role === "owner")
              .map((o) => (
                <option key={o.id} value={o.id}>
                  {o.name}
                </option>
              ))}
          </select>
        </label>
        {org ? (
          <>
            <div className="record-list">
              {members.map((m) => (
                <article key={m.id}>
                  <h3>{m.name}</h3>
                  <p>
                    {m.email} · {m.role}
                  </p>
                  {m.role !== "owner" && (
                    <form
                      onSubmit={(e) => {
                        e.preventDefault();
                        action("provider/team/role", {
                          organization_id: org,
                          user_id: m.id,
                          role: new FormData(e.currentTarget).get("role"),
                        });
                      }}
                    >
                      <label className="field">
                        Access for {m.name}
                        <select name="role" defaultValue={m.role}>
                          <option value="editor">Editor</option>
                          <option value="viewer">Viewer</option>
                          <option value="remove">Remove from team</option>
                        </select>
                      </label>
                      <button className="button secondary">
                        Update team access
                      </button>
                    </form>
                  )}
                </article>
              ))}
            </div>
            <form
              onSubmit={(e) => {
                e.preventDefault();
                const f = new FormData(e.currentTarget);
                action("provider/team/invite", {
                  organization_id: org,
                  email: f.get("email"),
                  role: f.get("role"),
                });
              }}
            >
              <h3>Invite a staff member</h3>
              <p>
                They need an account with a verified email. Invitations expire
                in seven days.
              </p>
              <label className="field">
                Staff email
                <input name="email" type="email" required maxLength={254} />
              </label>
              <label className="field">
                Invited role
                <select name="role">
                  <option value="editor">Editor</option>
                  <option value="viewer">Viewer</option>
                </select>
              </label>
              <button className="button">Send staff invitation</button>
            </form>
            <form
              onSubmit={(e) => {
                e.preventDefault();
                const f = new FormData(e.currentTarget);
                action("provider/transfers", {
                  organization_id: org,
                  recipient_id: f.get("recipient"),
                  reason: f.get("reason"),
                });
              }}
            >
              <h3>Transfer ownership</h3>
              <p>
                The recipient must consent. An independent operator reviews the
                request before access changes.
              </p>
              <label className="field">
                New owner
                <select name="recipient" required>
                  <option value="">Choose an existing staff member</option>
                  {members
                    .filter((m) => m.role !== "owner")
                    .map((m) => (
                      <option key={m.id} value={m.id}>
                        {m.name}
                      </option>
                    ))}
                </select>
              </label>
              <label className="field">
                Reason for transfer
                <textarea
                  name="reason"
                  required
                  minLength={15}
                  maxLength={2000}
                />
              </label>
              <button className="button secondary">
                Request ownership transfer
              </button>
            </form>
            <h3>Staff invitations</h3>
            <div className="record-list">
              {invitations.map((i) => (
                <article key={i.id}>
                  <h4>{i.name}</h4>
                  <p>
                    {i.email} · {i.role} · {i.status}
                  </p>
                  {i.status === "pending" && (
                    <button
                      className="button secondary"
                      onClick={() =>
                        action("provider/invitations/" + i.id + "/revoke", {
                          organization_id: org,
                        })
                      }
                    >
                      Revoke invitation
                    </button>
                  )}
                </article>
              ))}
            </div>
          </>
        ) : (
          <Empty title="Choose an organization you own.">
            Owners can invite staff, manage roles and request a reviewed
            transfer.
          </Empty>
        )}
      </section>
      <div className="record-list">
        {transfers.map((t) => (
          <article key={t.id}>
            <h3>{t.name}</h3>
            <span className="pill">{t.status}</span>
            <p>
              {t.decision_reason ||
                "Waiting for consent or independent review."}
            </p>
            {t.can_cancel && (
              <button
                className="button secondary"
                onClick={() =>
                  action("provider/transfers/" + t.id + "/cancel", {})
                }
              >
                Cancel transfer request
              </button>
            )}
            {t.requires_your_consent && (
              <button
                className="button"
                onClick={() =>
                  action("provider/transfers/" + t.id + "/consent", {})
                }
              >
                Consent to ownership review
              </button>
            )}
          </article>
        ))}
      </div>
    </>
  );
}
