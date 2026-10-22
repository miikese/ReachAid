"use client";
import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { api, APIError } from "@/lib/api";
import { useApp } from "./shell";
import { Notice } from "./services";

type Status = {
  last_email_status: string;
  mfa_enabled: boolean;
  mfa_authenticated: boolean;
  mfa_required: boolean;
  active_sessions: number;
  reauthentication_due: boolean;
  password_change_recommended: boolean;
  is_operator: boolean;
};
export default function Security() {
  const { user, refresh } = useApp();
  const userID = user?.id;
  const router = useRouter();
  const [status, setStatus] = useState<Status | null>(null);
  const [secret, setSecret] = useState("");
  const [codes, setCodes] = useState<string[]>([]);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [statusLoading, setStatusLoading] = useState(true);
  const [sessionExpired, setSessionExpired] = useState(false);
  const load = useCallback(async () => {
    if (!userID) return;
    setStatusLoading(true);
    setSessionExpired(false);
    setError("");
    try {
      setStatus(await api<Status>("auth/security"));
    } catch (e) {
      setStatus(null);
      setSessionExpired(e instanceof APIError && e.status === 401);
      setError(
        e instanceof Error
          ? e.message
          : "Unable to load account security settings.",
      );
    } finally {
      setStatusLoading(false);
    }
  }, [userID]);
  useEffect(() => {
    if (userID) Promise.resolve().then(load);
  }, [load, userID]);
  if (!user)
    return (
      <div className="container content-page">
        <h1>Account security</h1>
        <Link href="/login/?next=/dashboard/security/">
          Sign in to continue
        </Link>
      </div>
    );
  const submit = async (
    event: React.FormEvent<HTMLFormElement>,
    endpoint: string,
  ) => {
    event.preventDefault();
    setBusy(true);
    setError("");
    setMessage("");
    const form = event.currentTarget;
    const f = new FormData(form);
    try {
      const d = await api<{
        message: string;
        secret?: string;
        recovery_codes?: string[];
      }>(endpoint, "POST", {
        ...(f.has("password") ? { password: f.get("password") } : {}),
        ...(f.has("code") ? { code: f.get("code") } : {}),
        ...(f.has("new_password")
          ? { new_password: f.get("new_password") }
          : {}),
      });
      setMessage(d.message);
      if (d.secret) setSecret(d.secret);
      if (d.recovery_codes?.length) {
        setCodes(d.recovery_codes);
        setSecret("");
      }
      form.reset();
      await refresh();
      if (endpoint === "auth/password/change") {
        router.push("/login/?password=changed");
        return;
      }
      await load();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="container content-page">
      <p className="eyebrow">YOUR ACCOUNT</p>
      <h1>Keep your access safe.</h1>
      <nav className="workspace-nav">
        <Link href="/dashboard/">Account</Link>
        <Link href="/admin/">Operations</Link>
      </nav>
      {message && <Notice>{message}</Notice>}
      {error && <Notice error>{error}</Notice>}
      {statusLoading && !status && (
        <p role="status">Loading your account security status…</p>
      )}
      {!statusLoading && !status && (
        <div className="form-card">
          <h2>Account security is temporarily unavailable</h2>
          <p>
            You are not required to change your password to fix a connection
            error. Privileged operations still require MFA and reauthentication.
          </p>
          <button className="button secondary" onClick={() => void load()}>
            Retry loading security settings
          </button>{" "}
          <Link href="/dashboard/">Return to account dashboard</Link>
          {sessionExpired && (
            <p>
              <Link href="/login/?next=/dashboard/security/">
                Sign in again
              </Link>
            </p>
          )}
        </div>
      )}
      {status && (
        <p>
          {status.active_sessions} active sessions · Authenticator{" "}
          {status.mfa_enabled ? "enabled" : "not set up"} ·{" "}
          {status.mfa_authenticated
            ? "Second factor confirmed for this session"
            : "Second factor not confirmed for this session"}
        </p>
      )}
      {status && !user.email_verified && (
        <p>
          Email confirmation status:{" "}
          {status.last_email_status === "delivered"
            ? "Accepted by the email provider; check your inbox and spam folder."
            : status.last_email_status.replaceAll("_", " ")}
        </p>
      )}
      {status?.mfa_required && (
        <Notice>
          Operators must use an authenticator and confirm their password every
          15 minutes before accessing operations.
        </Notice>
      )}
      {status?.is_operator &&
        status.mfa_authenticated &&
        !status.reauthentication_due && (
          <Link className="button" href="/admin/">
            Continue to operations
          </Link>
        )}
      {status?.password_change_recommended && (
        <div>
          <Notice>
            Changing your initial password is recommended and optional. You can
            keep your current password and continue setting up your account.
          </Notice>
          <form onSubmit={(e) => submit(e, "auth/password/keep")}>
            <button className="button secondary" disabled={busy}>
              Keep my current password
            </button>
          </form>
        </div>
      )}
      {status && (
        <>
          {!user.email_verified && (
            <button
              className="button secondary"
              disabled={busy}
              onClick={async () => {
                try {
                  const d = await api<{ message: string }>(
                    "auth/email/resend",
                    "POST",
                    {},
                  );
                  setMessage(d.message);
                } catch (e) {
                  setError((e as Error).message);
                }
              }}
            >
              Resend email confirmation
            </button>
          )}
          {status && !status.mfa_enabled && (
            <section className="form-card">
              <h2>Set up an authenticator</h2>
              <p>
                Use an authenticator app that supports six-digit time-based
                codes. Save the recovery codes privately after activation.
              </p>
              {!secret ? (
                <form onSubmit={(e) => submit(e, "auth/mfa/setup")}>
                  <label className="field">
                    Current password
                    <input
                      type="password"
                      name="password"
                      required
                      maxLength={128}
                      autoComplete="current-password"
                    />
                  </label>
                  <button className="button" disabled={busy}>
                    Prepare authenticator setup
                  </button>
                </form>
              ) : (
                <>
                  <p>Enter this setup key in your authenticator app:</p>
                  <p className="private-evidence">
                    <code>{secret}</code>
                  </p>
                  <form onSubmit={(e) => submit(e, "auth/mfa/enable")}>
                    <label className="field">
                      Authenticator code
                      <input
                        name="code"
                        required
                        pattern="[0-9]{6}"
                        maxLength={6}
                        autoComplete="one-time-code"
                        inputMode="numeric"
                      />
                    </label>
                    <button className="button" disabled={busy}>
                      Enable authenticator
                    </button>
                  </form>
                </>
              )}
            </section>
          )}
          {!!codes.length && (
            <section className="form-card">
              <h2>Save your recovery codes now</h2>
              <p>
                Each code works once. These codes will not be shown again. Store
                them outside this device in a private password manager.
              </p>
              <ul>
                {codes.map((c) => (
                  <li key={c}>
                    <code>{c}</code>
                  </li>
                ))}
              </ul>
              <button className="button secondary" onClick={() => setCodes([])}>
                I have saved my codes
              </button>
            </section>
          )}
          {status?.mfa_enabled && !status.mfa_authenticated && (
            <section className="form-card">
              <h2>Confirm your second factor</h2>
              <form onSubmit={(e) => submit(e, "auth/mfa/verify")}>
                <label className="field">
                  Authenticator or recovery code
                  <input
                    name="code"
                    required
                    maxLength={16}
                    autoComplete="one-time-code"
                  />
                </label>
                <button className="button" disabled={busy}>
                  Confirm second factor
                </button>
              </form>
            </section>
          )}
          <section className="form-card">
            <h2>Confirm your identity again</h2>
            <form onSubmit={(e) => submit(e, "auth/reauthenticate")}>
              <label className="field">
                Current password
                <input
                  type="password"
                  name="password"
                  required
                  maxLength={128}
                  autoComplete="current-password"
                />
              </label>
              {status?.mfa_enabled && (
                <label className="field">
                  Authenticator or recovery code
                  <input
                    name="code"
                    required
                    maxLength={16}
                    autoComplete="one-time-code"
                  />
                </label>
              )}
              <button className="button" disabled={busy}>
                Confirm identity
              </button>
            </form>
          </section>
          <section className="form-card">
            <h2>Change password (optional)</h2>
            <p>
              You can keep your current password. If you choose to change it,
              all devices will be signed out.
            </p>
            <form onSubmit={(e) => submit(e, "auth/password/change")}>
              <label className="field">
                Current password
                <input
                  name="password"
                  type="password"
                  required
                  maxLength={128}
                  autoComplete="current-password"
                />
              </label>
              <label className="field">
                New password
                <input
                  name="new_password"
                  type="password"
                  required
                  minLength={status?.is_operator ? 16 : 12}
                  maxLength={128}
                  autoComplete="new-password"
                />
              </label>
              <button className="button" disabled={busy}>
                Update password and sign out
              </button>
            </form>
          </section>
          <section className="form-card">
            <h2>Sign out every device</h2>
            <p>This also closes your current session.</p>
            <form onSubmit={(e) => submit(e, "auth/logout-all")}>
              <label className="field">
                Current password
                <input
                  name="password"
                  type="password"
                  required
                  maxLength={128}
                  autoComplete="current-password"
                />
              </label>
              <button className="button danger" disabled={busy}>
                Sign out all devices
              </button>
            </form>
          </section>
        </>
      )}
    </div>
  );
}
