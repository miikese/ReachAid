"use client";
import {
  createContext,
  useContext,
  useEffect,
  useState,
  useCallback,
  type ReactNode,
} from "react";
import Link from "next/link";
import {
  ArrowUpRight,
  Sun,
  Moon,
  Menu,
  X,
  Bookmark,
  ArrowRight,
  WifiOff,
  ShieldCheck,
  MapPin,
} from "lucide-react";
import { api, setCSRF, type Config, type User } from "@/lib/api";
type ContextValue = {
  user: User | null;
  config: Config | null;
  refresh: () => Promise<void>;
};
const Context = createContext<ContextValue>({
  user: null,
  config: null,
  refresh: async () => {},
});
export const useApp = () => useContext(Context);
export function Mark() {
  return (
    <svg
      width="34"
      height="38"
      viewBox="0 0 40 44"
      fill="none"
      aria-hidden="true"
    >
      <path
        d="M20 2C9 2 3 9 3 18c0 11 17 24 17 24s17-13 17-24C37 9 31 2 20 2Z"
        fill="currentColor"
      />
      <path d="M11 19h7v-7h5v7h7v5h-7v7h-5v-7h-7z" fill="var(--paper)" />
      <path
        d="m26 6 8 8"
        stroke="var(--coral)"
        strokeWidth="5"
        strokeLinecap="round"
      />
    </svg>
  );
}
export function Shell({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null),
    [config, setConfig] = useState<Config | null>(null),
    [open, setOpen] = useState(false),
    [dark, setDark] = useState(false),
    [offline, setOffline] = useState(false);
  const refresh = useCallback(async () => {
    const d = await api<{ user: User | null }>("auth/me");
    setUser(d.user);
    setCSRF(d.user?.csrf || "");
  }, []);
  useEffect(() => {
    Promise.resolve()
      .then(refresh)
      .catch(() => {});
    api<Config>("config")
      .then(setConfig)
      .catch(() => {});
    const d = localStorage.getItem("reachaid-theme") === "dark";
    document.documentElement.dataset.theme = d ? "dark" : "light";
    requestAnimationFrame(() => setDark(d));
    const update = () => setOffline(!navigator.onLine);
    requestAnimationFrame(update);
    window.addEventListener("online", update);
    window.addEventListener("offline", update);
    if ("serviceWorker" in navigator)
      navigator.serviceWorker.register("/sw.js").catch(() => {});
    return () => {
      window.removeEventListener("online", update);
      window.removeEventListener("offline", update);
    };
  }, [refresh]);
  const theme = () => {
    const d = !dark;
    setDark(d);
    document.documentElement.dataset.theme = d ? "dark" : "light";
    localStorage.setItem("reachaid-theme", d ? "dark" : "light");
  };
  return (
    <Context.Provider value={{ user, config, refresh }}>
      <a className="skip-link" href="#main">
        Skip to content
      </a>
      <header className="site-header">
        <div className="nav-inner">
          <Link href="/" className="brand" aria-label="ReachAid home">
            <Mark />
            <span>
              reach<span>aid</span>
              <small>Good help. Closer.</small>
            </span>
          </Link>
          <nav
            className={open ? "nav-links is-open" : "nav-links"}
            aria-label="Main navigation"
          >
            <Link onClick={() => setOpen(false)} href="/explore/">
              Find support
            </Link>
            <Link onClick={() => setOpen(false)} href="/help-path/">
              HelpPath <span className="tiny-new">GUIDED</span>
            </Link>
            <Link onClick={() => setOpen(false)} href="/how-it-works/">
              How it works
            </Link>
            <Link onClick={() => setOpen(false)} href="/providers/join/">
              For organizations <ArrowUpRight size={13} />
            </Link>
          </nav>
          <div className="nav-actions">
            <button
              className="icon-button theme-button"
              onClick={theme}
              aria-label={dark ? "Use light theme" : "Use dark theme"}
            >
              {dark ? <Sun size={18} /> : <Moon size={18} />}
            </button>
            <Link
              className="account-link"
              href={user ? "/dashboard/" : "/login/"}
            >
              <Bookmark size={17} />
              <span>{user ? "My space" : "Sign in"}</span>
            </Link>
            <button
              className="icon-button menu-button"
              onClick={() => setOpen(!open)}
              aria-label={open ? "Close navigation" : "Open navigation"}
              aria-expanded={open}
            >
              {open ? <X /> : <Menu />}
            </button>
          </div>
        </div>
      </header>
      {config &&
        ["production", "staging"].includes(config.release) &&
        config.release_state !== "public" && (
          <div className="demo-banner">
            <strong>
              CONTROLLED{" "}
              {config.release_state === "pilot" ? "PILOT" : "STAGING"}
            </strong>
            <span>
              {user ? (
                user.email_verified &&
                (user.pilot_access ||
                  [
                    "super_admin",
                    "admin",
                    "verification_officer",
                    "moderator",
                  ].includes(user.role)) ? (
                  "Your account has directory access."
                ) : (
                  "Your account is awaiting pilot access approval."
                )
              ) : (
                <>
                  Directory access is limited to accounts approved by the
                  operator. <Link href="/login/">Sign in</Link>
                </>
              )}
            </span>
          </div>
        )}
      {config?.demo_mode && (
        <div className="demo-banner">
          DEMO DIRECTORY{" "}
          <span>
            Fictional services for testing. Do not use these listings to seek
            care.
          </span>
        </div>
      )}
      {offline && (
        <div className="offline-banner" role="status">
          <WifiOff size={16} />
          You’re offline. Previously viewed public listings may be available;
          details may have changed.
        </div>
      )}
      <main id="main" tabIndex={-1}>
        {children}
      </main>
      <section className="footer-cta container">
        <div className="footer-symbol">
          <Mark />
        </div>
        <div>
          <h2>Local knowledge. A stronger community.</h2>
          <p>Help people find the services your organization provides.</p>
        </div>
        <Link className="button light" href="/providers/join/">
          Join as an organization <ArrowRight size={16} />
        </Link>
      </section>
      <footer className="site-footer container">
        <div className="footer-brand">
          <Link className="brand" href="/">
            <Mark />
            <span>
              reach<span>aid</span>
            </span>
          </Link>
          <p>
            Find help. Build hope.
            <br />
            Connect communities.
          </p>
          <span className="location-label">
            <MapPin size={14} />
            Starting with Otukpo, Nigeria
          </span>
        </div>
        <div>
          <strong>Find your way</strong>
          <Link href="/explore/">Explore services</Link>
          <Link href="/help-path/">Guided discovery</Link>
          <Link href="/categories/">Service categories</Link>
        </div>
        <div>
          <strong>Build with us</strong>
          <Link href="/about/">About ReachAid</Link>
          <Link href="/providers/join/">For providers</Link>
          <Link href="/partners/">Community partners</Link>
          <Link href="/contact/">Contact</Link>
        </div>
        <div>
          <strong>Trust comes first</strong>
          <Link href="/trust-and-verification/">Our verification process</Link>
          <Link href="/accessibility/">Accessibility</Link>
          <Link href="/privacy/">Privacy</Link>
          <Link href="/terms/">Terms of use</Link>
        </div>
        <div className="footer-bottom">
          <span>
            © {new Date().getFullYear()} ReachAid · Made for people, with care.
          </span>
          <span>
            <ShieldCheck size={14} />
            Service information, not emergency response.
          </span>
        </div>
      </footer>
    </Context.Provider>
  );
}
