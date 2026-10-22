"use client";
import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import {
  ArrowRight,
  LockKeyhole,
  Bookmark,
  Download,
  LogOut,
  ShieldCheck,
} from "lucide-react";
import { api, APIError, type Service } from "@/lib/api";
import { useApp } from "./shell";
import { Notice, ServiceCard, Empty } from "./services";
export function AuthForm({ page }: { page: string }) {
  const { refresh, config } = useApp();
  const router = useRouter();
  const [message, setMessage] = useState(""),
    [error, setError] = useState(""),
    [busy, setBusy] = useState(false);
  const [email, setEmail] = useState("");
  const [rememberEmail, setRememberEmail] = useState(false);
  const [retryAccount, setRetryAccount] = useState(false);
  const register = page === "register",
    forgot = page === "forgot-password",
    reset = page === "reset-password",
    verify = page === "verify-email";
  const login = !register && !forgot && !reset && !verify;
  useEffect(() => {
    if (!login) return;
    Promise.resolve().then(() => {
      if (new URLSearchParams(location.search).get("password") === "changed")
        setMessage("Password updated. Sign in with your new password.");
      try {
        const saved = localStorage.getItem("reachaid-remembered-email") || "";
        setEmail((current) => current || saved);
        setRememberEmail(Boolean(saved));
      } catch {
        // Browser storage may be disabled; signing in still works.
      }
    });
  }, [login]);
  const title = register
    ? "A little closer to your community."
    : forgot
      ? "Let’s get you back in."
      : reset
        ? "Choose a fresh password."
        : verify
          ? "Confirm your email."
          : "Welcome back.";
  return (
    <div className="container auth-page">
      <div className="auth-intro">
        <p className="eyebrow">YOUR REACHAID SPACE</p>
        <h1>{title}</h1>
        <p>
          Save useful services and help keep local information accurate. Basic
          service discovery is open to guests after public release. Controlled
          pilot access requires operator approval.
        </p>
        <span className="auth-flower">
          <ShieldCheck size={65} strokeWidth={1} />
        </span>
      </div>
      <div className="form-card">
        <div className="form-symbol">
          <LockKeyhole size={24} />
        </div>
        <h2>
          {register
            ? "Create your account"
            : forgot
              ? "Recover your account"
              : reset
                ? "Reset password"
                : verify
                  ? "Verify email"
                  : "Sign in to ReachAid"}
        </h2>
        {message && <Notice>{message}</Notice>}
        {error && <Notice error>{error}</Notice>}
        {retryAccount && (
          <button
            className="button secondary"
            disabled={busy}
            onClick={async () => {
              setBusy(true);
              setError("");
              try {
                await refresh();
                router.replace("/dashboard/");
              } catch (error) {
                setError((error as Error).message);
              } finally {
                setBusy(false);
              }
            }}
          >
            Retry opening your account
          </button>
        )}
        <form
          onSubmit={async (e) => {
            e.preventDefault();
            setBusy(true);
            setError("");
            setRetryAccount(false);
            try {
              const fd = new FormData(e.currentTarget);
              let path = "auth/login";
              let data: Record<string, unknown> = {
                email: fd.get("email"),
                password: fd.get("password"),
              };
              if (register) {
                path = "auth/register";
                data = {
                  ...data,
                  name: fd.get("name"),
                  consent: fd.get("consent") === "on",
                };
              }
              if (forgot) {
                path = "auth/password/forgot";
                data = { email: fd.get("email") };
              }
              if (reset || verify) {
                path = verify ? "auth/email/verify" : "auth/password/reset";
                data = {
                  token:
                    new URLSearchParams(location.search).get("token") || "",
                  ...(reset ? { password: fd.get("password") } : {}),
                };
              }
              const d = await api<{ message: string }>(path, "POST", data);
              if (login) {
                try {
                  if (rememberEmail)
                    localStorage.setItem(
                      "reachaid-remembered-email",
                      email.trim(),
                    );
                  else localStorage.removeItem("reachaid-remembered-email");
                } catch {
                  // Remembering an email is optional.
                }
              }
              if (!forgot && !reset && !verify) {
                try {
                  await refresh();
                } catch (error) {
                  setRetryAccount(true);
                  setMessage(
                    "Sign-in succeeded, but account details could not be loaded. Retry opening your account when the connection recovers.",
                  );
                  throw error;
                }
                // A security-status outage must not strand a successfully
                // signed-in user on the login form. The backend still enforces
                // MFA and recent reauthentication for privileged operations.
                let security: {
                  mfa_required: boolean;
                  mfa_enabled: boolean;
                  mfa_authenticated: boolean;
                  reauthentication_due: boolean;
                  is_operator: boolean;
                };
                try {
                  security = await api<typeof security>("auth/security");
                } catch (error) {
                  if (error instanceof APIError && error.status === 401)
                    throw error;
                  router.replace("/dashboard/");
                  return;
                }
                if (
                  ((security.mfa_required || security.mfa_enabled) &&
                    !security.mfa_authenticated) ||
                  (security.mfa_required && security.reauthentication_due)
                ) {
                  router.replace("/dashboard/security/");
                  return;
                }
                const next =
                  new URLSearchParams(location.search).get("next") ||
                  (security.is_operator ? "/admin/" : "/dashboard/");
                router.replace(
                  next.startsWith("/") &&
                    !next.startsWith("//") &&
                    !/[\\\\\r\n]/.test(next) &&
                    !/^\/(login|register)(\/|\?|#|$)/.test(next)
                    ? next
                    : "/dashboard/",
                );
              } else {
                setMessage(d.message);
                if (reset || verify)
                  history.replaceState(null, "", location.pathname);
              }
            } catch (e) {
              setError((e as Error).message);
            } finally {
              setBusy(false);
            }
          }}
        >
          {register && (
            <label className="field">
              Your name
              <input
                name="name"
                required
                minLength={2}
                maxLength={80}
                autoComplete="name"
              />
            </label>
          )}
          {!reset && !verify && (
            <label className="field">
              Email address
              <input
                name="email"
                type="email"
                required
                autoComplete={login ? "username" : "email"}
                maxLength={254}
                value={email}
                onChange={(e) => setEmail(e.target.value)}
              />
            </label>
          )}
          {!forgot && !verify && (
            <label className="field">
              Password
              <input
                name="password"
                aria-label="Password"
                type="password"
                required
                minLength={register || reset ? 12 : 1}
                maxLength={128}
                autoComplete={
                  register || reset ? "new-password" : "current-password"
                }
              />
              {(register || reset) && (
                <small>
                  Use at least 12 characters. A longer unique passphrase works
                  well.
                </small>
              )}
            </label>
          )}
          {register && (
            <label className="checkbox-label">
              <input name="consent" type="checkbox" required />I agree to the{" "}
              <Link href="/terms/">terms</Link> and have read the{" "}
              <Link href="/privacy/">privacy notice</Link>.
            </label>
          )}
          {login && (
            <>
              <label className="checkbox-label">
                <input
                  type="checkbox"
                  name="remember-email"
                  checked={rememberEmail}
                  onChange={(e) => {
                    setRememberEmail(e.target.checked);
                    if (!e.target.checked) {
                      try {
                        localStorage.removeItem("reachaid-remembered-email");
                      } catch {
                        /* Optional browser storage. */
                      }
                    }
                  }}
                />
                Remember my email on this device
              </label>
              <p>
                <small>
                  Use your browser’s password manager to save your password.
                  Leave this unchecked on a shared device.
                </small>
              </p>
            </>
          )}
          <button
            className="button full-width"
            disabled={busy || (register && config?.registration_open === false)}
          >
            {busy
              ? "Please wait…"
              : register
                ? "Create account"
                : forgot
                  ? "Prepare recovery instructions"
                  : reset
                    ? "Update password"
                    : verify
                      ? "Confirm email"
                      : "Sign in"}
            <ArrowRight size={17} />
          </button>
        </form>
        {!register && !forgot && !reset && !verify && (
          <Link className="text-link auth-help" href="/forgot-password/">
            Forgot your password?
          </Link>
        )}
        <p className="auth-switch">
          {register ? "Already have an account? " : "New here? "}
          <Link href={register ? "/login/" : "/register/"}>
            {register ? "Sign in" : "Create an account"}
          </Link>
        </p>
        {register && config?.registration_open === false && (
          <Notice>
            Registration is currently closed while account email and recovery
            are prepared.
          </Notice>
        )}
        {(forgot || register) && config?.mail_delivery === "capture" && (
          <small>
            Email delivery is not configured in this development release.
            Verification and recovery links are captured privately for the local
            operator; no email is sent.
          </small>
        )}
      </div>
    </div>
  );
}
export function Dashboard({ page }: { page: string }) {
  const { user, refresh } = useApp();
  const router = useRouter();
  const [items, setItems] = useState<Service[]>([]),
    [reports, setReports] = useState<Record<string, string>[]>([]),
    [message, setMessage] = useState(""),
    [error, setError] = useState(""),
    [offline, setOffline] = useState(false);
  useEffect(() => {
    if (user) {
      api<{ items: Service[] }>("users/me/saved-services")
        .then((d) => setItems(d.items))
        .catch((e) => setError(e.message));
      api<{ items: Record<string, string>[] }>("users/me/listing-reports")
        .then((d) => setReports(d.items))
        .catch((e) => setError(e.message));
    }
    Promise.resolve().then(() =>
      setOffline(localStorage.getItem("reachaid-offline-public") === "1"),
    );
  }, [user]);
  if (!user)
    return (
      <div className="container content-page">
        <h1>Your own place to keep useful connections.</h1>
        <p>Sign in to save services and manage your account.</p>
        <Link className="button" href="/login/?next=/dashboard/">
          Sign in <ArrowRight size={17} />
        </Link>
      </div>
    );
  const download = async () => {
    try {
      const data = await api("users/me/export");
      const url = URL.createObjectURL(
        new Blob([JSON.stringify(data, null, 2)], { type: "application/json" }),
      );
      const a = document.createElement("a");
      a.href = url;
      a.download = "reachaid-account.json";
      a.click();
      URL.revokeObjectURL(url);
    } catch (e) {
      setError((e as Error).message);
    }
  };
  return (
    <div className="container content-page">
      <p className="eyebrow">YOUR COMMUNITY, WITHIN REACH</p>
      <h1>Hello, {user.name}.</h1>
      <p>Useful connections. Thoughtfully kept.</p>
      <nav className="workspace-nav" aria-label="Account sections">
        <Link href="/dashboard/">Overview</Link>
        <Link href="/dashboard/saved/">Saved services</Link>
        <Link href="/dashboard/reports/">My reports</Link>
        <Link href="/dashboard/settings/">Settings</Link>
        <Link href="/dashboard/security/">Security</Link>
        <Link href="/dashboard/privacy/">Privacy</Link>
        {["admin", "super_admin", "moderator", "verification_officer"].includes(
          user.role,
        ) && <Link href="/admin/">Administration</Link>}
        <Link href="/provider/">Organization workspace</Link>
      </nav>
      {message && <Notice>{message}</Notice>}
      {error && <Notice error>{error}</Notice>}
      {page.endsWith("privacy") ? (
        <div className="form-card">
          <h2>Your data. Your choices.</h2>
          <p>
            Account information and reports are kept on the server. Remembering
            your sign-in email on this device is optional. ReachAid never saves
            your password in browser storage.
          </p>
          <button className="button secondary" onClick={download}>
            <Download size={16} />
            Export my account data
          </button>
          <label className="checkbox-label">
            <input
              type="checkbox"
              checked={offline}
              onChange={async (e) => {
                const v = e.target.checked;
                setOffline(v);
                localStorage.setItem("reachaid-offline-public", v ? "1" : "0");
                if (!v) await caches.delete("reachaid-public-v1");
              }}
            />
            Keep previously viewed public listings offline on this device
          </label>
          <small>
            Optional. Cached public details can be stale. Do not enable on a
            shared device if your browsing could be sensitive.
          </small>
          <hr />
          <h3>Delete my account</h3>
          <form
            onSubmit={async (e) => {
              e.preventDefault();
              const f = new FormData(e.currentTarget);
              try {
                await api("users/me", "DELETE", {
                  password: f.get("password"),
                  confirmation: f.get("confirmation"),
                });
                await refresh();
                router.push("/");
              } catch (e) {
                setError((e as Error).message);
              }
            }}
          >
            <label className="field">
              Current password
              <input
                name="password"
                aria-label="Current password"
                type="password"
                autoComplete="current-password"
                required
              />
            </label>
            <label className="field">
              Type DELETE to confirm
              <input name="confirmation" required pattern="DELETE" />
            </label>
            <button className="button danger">
              Permanently delete my account
            </button>
          </form>
        </div>
      ) : page.endsWith("settings") ? (
        <div className="form-card">
          <h2>Profile settings</h2>
          <p>
            {user.email} ·{" "}
            {user.email_verified
              ? "Email verified"
              : "Email verification pending"}
          </p>
          <form
            onSubmit={async (e) => {
              e.preventDefault();
              try {
                await api("users/me", "PATCH", {
                  name: new FormData(e.currentTarget).get("name"),
                });
                await refresh();
                setMessage("Profile updated.");
              } catch (e) {
                setError((e as Error).message);
              }
            }}
          >
            <label className="field">
              Your name
              <input
                name="name"
                defaultValue={user.name}
                required
                minLength={2}
                maxLength={80}
              />
            </label>
            <button className="button">Save name</button>
          </form>
          <button
            className="button secondary"
            onClick={async () => {
              await api("auth/logout", "POST", {});
              await refresh();
              router.push("/");
            }}
          >
            <LogOut size={16} />
            Sign out
          </button>
        </div>
      ) : page.endsWith("reports") ? (
        <>
          <h2>Your corrections</h2>
          {reports.length ? (
            <div className="record-list">
              {reports.map((r) => (
                <article key={r.id}>
                  <span className="pill">{r.status}</span>
                  <h3>{r.category}</h3>
                  <p>{r.description}</p>
                  <small>
                    {r.resolution || "Awaiting a moderator’s review."}
                  </small>
                </article>
              ))}
            </div>
          ) : (
            <Empty title="No reports submitted yet.">
              When you report an issue while signed in, you can follow its
              review here.
            </Empty>
          )}
        </>
      ) : (
        <>
          <div className="section-heading">
            <h2>
              <Bookmark size={23} />
              Saved services
            </h2>
            <small>Saved securely to your account</small>
          </div>
          {items.length ? (
            <div className="service-grid">
              {items.map((item) => (
                <div key={item.id}>
                  <ServiceCard item={item} />
                  <button
                    className="text-link"
                    onClick={async () => {
                      try {
                        await api(
                          "users/me/saved-services/" + item.id,
                          "DELETE",
                        );
                        setItems(items.filter((i) => i.id !== item.id));
                      } catch (e) {
                        setError((e as Error).message);
                      }
                    }}
                  >
                    Remove saved service
                  </button>
                </div>
              ))}
            </div>
          ) : (
            <Empty title="Keep a useful connection close.">
              Open a service and choose Save. Your saved services will appear
              here.
            </Empty>
          )}
        </>
      )}
    </div>
  );
}
