"use client";
import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import {
  ArrowUpRight,
  Bookmark,
  Phone,
  MapPin,
  ShieldCheck,
  Clock3,
  Flag,
  Globe,
  Copy,
  Check,
} from "lucide-react";
import { api, date, type Service } from "@/lib/api";
import { useApp } from "./shell";
import { TrustBadge, Notice } from "./services";
export default function Detail() {
  const [item, setItem] = useState<Service | null>(null),
    [error, setError] = useState(""),
    [saved, setSaved] = useState(false),
    [message, setMessage] = useState("");
  const { user } = useApp();
  const router = useRouter();
  useEffect(() => {
    const id = new URLSearchParams(location.search).get("id");
    if (!id) {
      Promise.resolve().then(() =>
        setError("Choose a service from the directory."),
      );
      return;
    }
    api<Service>("services/" + encodeURIComponent(id))
      .then((s) => {
        setItem(s);
        if (
          localStorage.getItem("reachaid-offline-public") === "1" &&
          navigator.serviceWorker.controller
        )
          navigator.serviceWorker.controller.postMessage({
            type: "CACHE_PUBLIC",
            url: "/api/v1/services/" + s.id,
          });
      })
      .catch((e) => {
        if (!navigator.onLine)
          caches.open("reachaid-public-v1").then(async (c) => {
            const r = await c.match("/api/v1/services/" + id);
            if (r) {
              setItem(await r.json());
              const synced = r.headers.get("X-ReachAid-Synced");
              setMessage(
                "Offline copy: information may have changed. " +
                  (synced ? "Last synced " + date(synced) + ". " : "") +
                  "Confirm current details before travelling.",
              );
            } else setError(e.message);
          });
        else setError(e.message);
      });
  }, []);
  const save = async () => {
    if (!user) {
      router.push(
        "/login/?next=" +
          encodeURIComponent(location.pathname + location.search),
      );
      return;
    }
    try {
      await api("users/me/saved-services", "POST", { service_id: item?.id });
      setSaved(true);
      setMessage("Saved to your account.");
    } catch (e) {
      setMessage((e as Error).message);
    }
  };
  return (
    <div className="container detail-page">
      <Link className="back-link" href="/explore/">
        ← Back to service directory
      </Link>
      {error && <Notice error>{error}</Notice>}
      {!item && !error && <p role="status">Loading service information…</p>}
      {item && (
        <>
          <div className="detail-heading">
            <div>
              <p className="eyebrow">
                {item.category.replaceAll("-", " ")} · {item.city}, {item.state}
              </p>
              <h1>{item.name}</h1>
              <p>{item.organization}</p>
            </div>
            <button className="button secondary" onClick={save}>
              {saved ? <Check size={17} /> : <Bookmark size={17} />}{" "}
              {saved ? "Saved" : "Save service"}
            </button>
          </div>
          {item.is_demo && (
            <Notice>
              This is a fictional DEMO service. Its location, services and
              review status are test data.
            </Notice>
          )}
          {message && <Notice>{message}</Notice>}
          <div className="detail-layout">
            <div>
              <section className="detail-section">
                <h2>What you need to know.</h2>
                <p>{item.description}</p>
                <h3>Who can use this service?</h3>
                <p>{item.eligibility}</p>
                <h3>Cost information</h3>
                <p>
                  {item.cost === "unknown"
                    ? "Fees have not been confirmed. Contact the organization."
                    : item.cost.replaceAll("-", " ") +
                      " · Confirm current fees before travelling."}
                </p>
                <h3>Accessibility</h3>
                <p>
                  {item.accessibility.length
                    ? item.accessibility
                        .map((s) => s.replaceAll("-", " "))
                        .join(", ") +
                      " reported. Contact the service to confirm your needs."
                    : "Accessibility information has not been confirmed."}
                </p>
                <h3>Languages</h3>
                <p>{item.languages.join(", ") || "Not confirmed"}</p>
              </section>
              <section className="detail-section">
                <h2>
                  <Clock3 size={21} />
                  Listed opening hours
                </h2>
                {Object.keys(item.hours || {}).length ? (
                  <dl className="hours-list">
                    {Object.entries(item.hours).map(([day, hours]) => (
                      <div key={day}>
                        <dt>{day}</dt>
                        <dd>{hours}</dd>
                      </div>
                    ))}
                  </dl>
                ) : (
                  <p>Opening hours have not been confirmed.</p>
                )}
                <small>
                  {item.time_zone} · A schedule does not confirm staff,
                  appointments, or live availability.
                </small>
              </section>
              <section className="detail-section">
                <h2>
                  <MapPin size={22} />
                  Location & contact
                </h2>
                <p>{item.public_address || "Public address not confirmed."}</p>
                <p>
                  {item.city}, {item.state}, {item.country}
                </p>
                <div className="button-row">
                  {item.phone ? (
                    <a className="button" href={"tel:" + item.phone}>
                      <Phone size={16} />
                      Call organization
                    </a>
                  ) : (
                    <span className="muted">No confirmed telephone number</span>
                  )}
                  {item.website && (
                    <a
                      className="button secondary"
                      href={item.website}
                      target="_blank"
                      rel="noreferrer"
                    >
                      <Globe size={16} />
                      Website <ArrowUpRight size={14} />
                    </a>
                  )}
                  {item.latitude !== null && item.longitude !== null && (
                    <a
                      className="button secondary"
                      href={
                        "https://www.openstreetmap.org/?mlat=" +
                        item.latitude +
                        "&mlon=" +
                        item.longitude +
                        "#map=16/" +
                        item.latitude +
                        "/" +
                        item.longitude
                      }
                      target="_blank"
                      rel="noreferrer"
                    >
                      View public location <ArrowUpRight size={15} />
                    </a>
                  )}
                </div>
              </section>
              <section className="report-invitation">
                <Flag size={23} />
                <div>
                  <h3>Something doesn’t look right?</h3>
                  <p>Your correction goes privately to our review queue.</p>
                </div>
                <Link
                  className="text-link"
                  href={"/report-an-issue/?id=" + item.id}
                >
                  Report an issue <ArrowRightIcon />
                </Link>
              </section>
            </div>
            <aside className="trust-passport">
              <div className="passport-title">
                <ShieldCheck size={24} />
                <span>
                  TRUST PASSPORT<small>Information you can understand.</small>
                </span>
              </div>
              <TrustBadge status={item.trust_status} />
              <dl>
                <dt>Verification source</dt>
                <dd>{item.source_category}</dd>
                <dt>Last independently reviewed</dt>
                <dd>{date(item.last_verified_at)}</dd>
                <dt>Last updated</dt>
                <dd>{date(item.updated_at)}</dd>
                <dt>Availability confirmed</dt>
                <dd>{date(item.last_availability_at)}</dd>
                <dt>Next review due</dt>
                <dd>{date(item.review_due_at)}</dd>
              </dl>
              {item.fee_information && (
                <p>Public fee information: {item.fee_information}</p>
              )}
              <h3>What has been confirmed?</h3>
              <dl>
                {[
                  "identity",
                  "contact",
                  "hours",
                  "services",
                  "accessibility",
                  "availability",
                  "fees",
                ].map((field) => {
                  const c = item.field_confirmations?.[field];
                  return (
                    <div key={field}>
                      <dt>{field[0].toUpperCase() + field.slice(1)}</dt>
                      <dd>
                        {c
                          ? `${c.status === "current" ? "Confirmed" : "Expired"} · review due ${date(c.expires_at)}`
                          : "Not independently confirmed"}
                      </dd>
                    </div>
                  );
                })}
              </dl>
              {item.stale && (
                <Notice>This information is due for reconfirmation.</Notice>
              )}
              <p>
                Verification records a review of information. It does not
                guarantee care, eligibility, service quality, or availability.
              </p>
              {item.source_url && (
                <a
                  className="text-link"
                  href={item.source_url}
                  target="_blank"
                  rel="noreferrer"
                >
                  View public source <ArrowUpRight size={14} />
                </a>
              )}
              <Link className="text-link" href="/trust-and-verification/">
                How verification works <ArrowUpRight size={14} />
              </Link>
              <button
                className="button secondary"
                onClick={() =>
                  navigator.clipboard
                    .writeText(location.href)
                    .then(() => setMessage("Service link copied."))
                    .catch(() =>
                      setMessage(
                        "Copy the page address to share this listing.",
                      ),
                    )
                }
              >
                <Copy size={15} />
                Copy service link
              </button>
            </aside>
          </div>
          <section className="alternatives">
            <h2>Keep your options open.</h2>
            <p>
              If this service can’t help, explore other information in the same
              category.
            </p>
            <Link
              className="button secondary"
              href={
                "/explore/?category=" +
                item.category +
                "&city=" +
                encodeURIComponent(item.city)
              }
            >
              Find similar services <ArrowUpRight size={16} />
            </Link>
          </section>
        </>
      )}
    </div>
  );
}
function ArrowRightIcon() {
  return <ArrowUpRight size={16} />;
}
export function Report() {
  const [id, setID] = useState(""),
    [category, setCategory] = useState("phone"),
    [description, setDescription] = useState(""),
    [message, setMessage] = useState(""),
    [error, setError] = useState(""),
    [busy, setBusy] = useState(false);
  useEffect(() => {
    Promise.resolve().then(() =>
      setID(new URLSearchParams(location.search).get("id") || ""),
    );
  }, []);
  return (
    <div className="container form-page">
      <p className="eyebrow">COMMUNITY SIGNAL</p>
      <h1>
        A small correction.
        <br />A more useful directory.
      </h1>
      <p>
        Tell us about inaccurate information. Reports stay private while
        moderators check the facts.
      </p>
      {message ? (
        <Notice>
          {message} <Link href="/explore/">Return to services</Link>
        </Notice>
      ) : (
        <form
          className="form-card"
          onSubmit={async (e) => {
            e.preventDefault();
            setBusy(true);
            setError("");
            try {
              const fd = new FormData(e.currentTarget);
              const d = await api<{ message: string }>(
                "listing-reports",
                "POST",
                {
                  service_id: id,
                  category,
                  description,
                  website: fd.get("website") || "",
                },
              );
              setMessage(d.message);
            } catch (e) {
              setError((e as Error).message);
            } finally {
              setBusy(false);
            }
          }}
        >
          {id ? (
            <p className="muted">
              Reporting service reference: {id.slice(0, 8)}
            </p>
          ) : (
            <Notice error>
              Open a service listing and choose “Report an issue” to select the
              relevant service.
            </Notice>
          )}
          <label className="field">
            What needs checking?
            <select
              value={category}
              onChange={(e) => setCategory(e.target.value)}
            >
              {[
                ["phone", "Telephone number does not work"],
                ["location", "Location is incorrect"],
                ["service", "Service is no longer offered"],
                ["hours", "Opening hours are incorrect"],
                ["unavailable", "Facility temporarily unavailable"],
                ["accessibility", "Accessibility information is incorrect"],
                ["existence", "Listed organization needs verification"],
                ["other", "Something else"],
              ].map(([id, label]) => (
                <option value={id} key={id}>
                  {label}
                </option>
              ))}
            </select>
          </label>
          <label className="field">
            What did you notice? (optional)
            <textarea
              maxLength={1000}
              rows={5}
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="Keep it factual. Do not include names of staff, medical information, private addresses or personal accusations."
            />
          </label>
          <label className="honeypot" aria-hidden="true">
            Website
            <input name="website" tabIndex={-1} autoComplete="off" />
          </label>
          {error && <Notice error>{error}</Notice>}
          <button className="button" disabled={busy || !id}>
            {busy ? "Submitting…" : "Submit for review"}
          </button>
          <small>
            You don’t need an account or contact details to report a correction.
          </small>
        </form>
      )}
    </div>
  );
}
