"use client";
import { useCallback, useEffect, useState, lazy, Suspense } from "react";
import {
  Search,
  MapPin,
  SlidersHorizontal,
  List,
  Map as MapIcon,
  ArrowRight,
  LocateFixed,
  X,
} from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { api, query, type Service, type Category } from "@/lib/api";
import { ServiceCard, Notice, Empty } from "./services";
const ServiceMap = lazy(() => import("./map"));
const emptyFilters = {
  q: "",
  city: "Otukpo",
  category: "",
  state: "",
  trust: "",
  accessibility: "",
  cost: "",
  open_now: false,
};
export default function Explore() {
  const [filters, setFilters] = useState(emptyFilters),
    [items, setItems] = useState<Service[]>([]),
    [categories, setCategories] = useState<Category[]>([]),
    [total, setTotal] = useState(0),
    [offset, setOffset] = useState(0),
    [loading, setLoading] = useState(true),
    [error, setError] = useState(""),
    [map, setMap] = useState(false),
    [ready, setReady] = useState(false),
    [near, setNear] = useState<{
      lat: number;
      lng: number;
      radius_km: number;
    } | null>(null);
  const load = useCallback(
    async (f: typeof emptyFilters, start = 0, location: typeof near = null) => {
      setLoading(true);
      setError("");
      try {
        const d = await api<{ items: Service[]; total: number }>(
          "search/services?" +
            query({ ...f, ...location, offset: start, limit: 9 }),
        );
        setItems(d.items);
        setTotal(d.total);
        setOffset(start);
        const u = "/explore/?" + query(f);
        window.history.replaceState(null, "", u);
      } catch (e) {
        setError((e as Error).message);
      } finally {
        setLoading(false);
      }
    },
    [],
  );
  useEffect(() => {
    const q = new URLSearchParams(window.location.search);
    const f = { ...emptyFilters };
    Object.keys(f).forEach((k) => {
      if (k === "open_now") f.open_now = q.get(k) === "true";
      else if (q.has(k))
        f[k as Exclude<keyof typeof f, "open_now">] = q.get(k) || "";
    });
    Promise.resolve().then(() => {
      setFilters(f);
      setReady(true);
      load(f);
    });
    api<{ items: Category[] }>("categories")
      .then((d) => setCategories(d.items))
      .catch(() => {});
  }, [load]);
  const locate = () => {
    if (!navigator.geolocation) {
      setError("This device does not support location. Enter a city instead.");
      return;
    }
    navigator.geolocation.getCurrentPosition(
      (p) => {
        const point = {
          lat: p.coords.latitude,
          lng: p.coords.longitude,
          radius_km: 25,
        };
        setNear(point);
        load({ ...filters, city: "" }, 0, point);
      },
      () =>
        setError(
          "Location could not be shared. You can search by city without giving location permission.",
        ),
      { enableHighAccuracy: false, timeout: 15000, maximumAge: 60000 },
    );
  };
  return (
    <div className="container directory-page">
      <div className="page-heading">
        <p className="eyebrow">SUPPORT, WITH A CLEARER PICTURE</p>
        <h1>Find your next step.</h1>
        <p>
          Explore local services, compare information, and check what’s been
          verified.
        </p>
      </div>
      <form
        className="directory-search"
        onSubmit={(e) => {
          e.preventDefault();
          setNear(null);
          load(filters);
        }}
      >
        <label>
          <Search size={20} />
          <span className="sr-only">Search services</span>
          <input
            aria-label="Search services"
            value={filters.q}
            onChange={(e) => setFilters({ ...filters, q: e.target.value })}
            placeholder="Service, support, or organization"
            maxLength={150}
          />
        </label>
        <label>
          <MapPin size={19} />
          <span className="sr-only">City or area</span>
          <input
            aria-label="City or area"
            value={filters.city}
            onChange={(e) => setFilters({ ...filters, city: e.target.value })}
            placeholder="City or area"
            maxLength={100}
          />
        </label>
        <button className="button">
          Search <ArrowRight size={17} />
        </button>
      </form>
      <div className="directory-layout">
        <aside className="filters">
          <h2>
            <SlidersHorizontal size={17} />
            Refine your search
          </h2>
          <label>
            Category
            <select
              value={filters.category}
              onChange={(e) =>
                setFilters({ ...filters, category: e.target.value })
              }
            >
              <option value="">All categories</option>
              {categories.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
            </select>
          </label>
          <label>
            State
            <input
              value={filters.state}
              onChange={(e) =>
                setFilters({ ...filters, state: e.target.value })
              }
              placeholder="e.g. Benue"
              maxLength={100}
            />
          </label>
          <label>
            Information status
            <select
              value={filters.trust}
              onChange={(e) =>
                setFilters({ ...filters, trust: e.target.value })
              }
            >
              <option value="">All statuses</option>
              <option value="verified">Verified information</option>
              <option value="needs-reconfirmation">Needs reconfirmation</option>
              <option value="unverified">Not yet verified</option>
              <option value="under-review">Under review</option>
            </select>
          </label>
          <label>
            Cost
            <select
              value={filters.cost}
              onChange={(e) => setFilters({ ...filters, cost: e.target.value })}
            >
              <option value="">Any / not confirmed</option>
              <option value="free">Confirmed no-cost information</option>
              <option value="paid">Confirmed paid information</option>
              <option value="sliding-scale">Confirmed sliding scale</option>
            </select>
          </label>
          <label>
            Accessibility
            <select
              value={filters.accessibility}
              onChange={(e) =>
                setFilters({ ...filters, accessibility: e.target.value })
              }
            >
              <option value="">No specific requirement</option>
              <option value="step-free">Step-free access reported</option>
              <option value="accessible-toilet">
                Accessible toilet reported
              </option>
              <option value="sign-language">Sign language reported</option>
            </select>
          </label>
          <label className="checkbox-label">
            <input
              type="checkbox"
              checked={filters.open_now}
              onChange={(e) =>
                setFilters({ ...filters, open_now: e.target.checked })
              }
            />
            Within listed opening hours
          </label>
          <small>
            Hours describe a schedule, not live availability. Contact the
            service before travelling.
          </small>
          <button className="button" onClick={() => load(filters, 0, near)}>
            Apply filters
          </button>
          <button
            className="text-link"
            onClick={() => {
              setFilters(emptyFilters);
              setNear(null);
              load(emptyFilters);
            }}
          >
            Reset filters
          </button>
          <button className="button secondary" onClick={locate}>
            <LocateFixed size={15} />
            Use my location
          </button>
          <small>
            Optional. Coordinates are used for this search and are not added to
            a search history.
          </small>
        </aside>
        <section
          className="directory-results"
          aria-label="Service search results"
        >
          <div className="results-toolbar">
            <p role="status">
              {loading
                ? "Finding services…"
                : `${total} ${total === 1 ? "service" : "services"} found`}
              {near && <small>Within 25 km of your shared location</small>}
            </p>
            <div className="view-toggle" role="group" aria-label="Results view">
              <button aria-pressed={!map} onClick={() => setMap(false)}>
                <List size={16} />
                List
              </button>
              <button aria-pressed={map} onClick={() => setMap(true)}>
                <MapIcon size={16} />
                Map
              </button>
            </div>
          </div>
          {error && (
            <Notice error>
              {error}{" "}
              <button onClick={() => load(filters, offset, near)}>
                Retry search
              </button>
            </Notice>
          )}
          {loading ? (
            <div className="service-grid search-grid" aria-busy="true">
              {[1, 2, 3].map((i) => (
                <div className="skeleton-card" key={i} />
              ))}
            </div>
          ) : items.length ? (
            <>
              {map ? (
                <>
                  <Notice>
                    Loading the map connects to OpenStreetMap. The list works
                    without a map.
                  </Notice>
                  <Suspense fallback={<p role="status">Loading map…</p>}>
                    <ServiceMap items={items} />
                  </Suspense>
                </>
              ) : (
                <div className="service-grid search-grid">
                  {items.map((i) => (
                    <ServiceCard item={i} key={i.id} />
                  ))}
                </div>
              )}
              <div className="pagination">
                <button
                  className="button secondary"
                  disabled={offset === 0}
                  onClick={() => load(filters, Math.max(0, offset - 9), near)}
                >
                  Previous
                </button>
                <span>Page {Math.floor(offset / 9) + 1}</span>
                <button
                  className="button secondary"
                  disabled={offset + 9 >= total}
                  onClick={() => load(filters, offset + 9, near)}
                >
                  Next
                </button>
              </div>
              <p className="ranking-note">
                Results prioritize an exact name match, current verification,
                then recent updates. No paid placement.
              </p>
            </>
          ) : ready && !error ? (
            <Empty />
          ) : null}
        </section>
      </div>
    </div>
  );
}
export function HelpPath() {
  const router = useRouter();
  const [step, setStep] = useState(0),
    [category, setCategory] = useState("healthcare"),
    [city, setCity] = useState("Otukpo"),
    [accessibility, setAccessibility] = useState(""),
    [cost, setCost] = useState("");
  const titles = [
    "What kind of support would help?",
    "Where should we look?",
    "Anything that would make access easier?",
  ];
  return (
    <div className="container guided-page">
      <Link className="back-link" href="/">
        ← Back to ReachAid
      </Link>
      <div className="guided-heading">
        <span className="pill">HELPPATH</span>
        <p>A clearer path, one question at a time.</p>
      </div>
      <div className="step-progress" aria-label={`Step ${step + 1} of 3`}>
        {[0, 1, 2].map((i) => (
          <span className={i <= step ? "complete" : ""} key={i} />
        ))}
      </div>
      <form
        className="guided-card"
        onSubmit={(e) => {
          e.preventDefault();
          if (step < 2) setStep(step + 1);
          else
            router.push(
              "/explore/?" + query({ category, city, accessibility, cost }),
            );
        }}
      >
        <p className="eyebrow">QUESTION 0{step + 1} OF 03</p>
        <h1>{titles[step]}</h1>
        {step === 0 ? (
          <div className="help-options">
            {[
              ["healthcare", "General healthcare"],
              ["maternal-child", "Maternal & child health"],
              ["food", "Food & essentials"],
              ["education", "Education & skills"],
              ["disability", "Disability support"],
              ["community", "Community support"],
            ].map(([id, name]) => (
              <label key={id} className={category === id ? "selected" : ""}>
                <input
                  type="radio"
                  name="category"
                  value={id}
                  checked={category === id}
                  onChange={() => setCategory(id)}
                />
                {name}
                <ArrowRight size={17} />
              </label>
            ))}
          </div>
        ) : step === 1 ? (
          <label className="field">
            City or area
            <input
              aria-label="City or area"
              required
              value={city}
              onChange={(e) => setCity(e.target.value)}
              maxLength={100}
            />
            <small>
              Our initial community is Otukpo, Benue. You can search elsewhere,
              but coverage may be limited.
            </small>
          </label>
        ) : (
          <>
            <label className="field">
              Accessibility requirement (optional)
              <select
                value={accessibility}
                onChange={(e) => setAccessibility(e.target.value)}
              >
                <option value="">No specific requirement</option>
                <option value="step-free">Step-free access</option>
                <option value="accessible-toilet">Accessible toilet</option>
                <option value="sign-language">Sign language</option>
              </select>
            </label>
            <label className="field">
              Cost preference (optional)
              <select value={cost} onChange={(e) => setCost(e.target.value)}>
                <option value="">Show all options</option>
                <option value="free">Confirmed no-cost information only</option>
              </select>
            </label>
            <p className="muted">
              You don’t need to share medical information, your identity, or a
              diagnosis.
            </p>
          </>
        )}
        <div className="guided-actions">
          {step > 0 ? (
            <button
              type="button"
              className="text-link"
              onClick={() => setStep(step - 1)}
            >
              ← Back
            </button>
          ) : (
            <span />
          )}
          <button className="button">
            {step === 2 ? "Find my options" : "Continue"}
            <ArrowRight size={17} />
          </button>
        </div>
      </form>
      <p className="guided-privacy">
        Simple filters, no profiling. Your answers are not saved to an account.
      </p>
    </div>
  );
}
export function CategoryList() {
  const [items, setItems] = useState<Category[]>([]),
    [error, setError] = useState("");
  useEffect(() => {
    api<{ items: Category[] }>("categories")
      .then((d) => setItems(d.items))
      .catch((e) => setError(e.message));
  }, []);
  return (
    <div className="container content-page">
      <p className="eyebrow">MANY NEEDS. ONE PLACE TO BEGIN.</p>
      <h1>Explore service categories.</h1>
      <p>
        Healthcare is our first focus. Other categories may not yet have
        published services.
      </p>
      {error && <Notice error>{error}</Notice>}
      <div className="category-index">
        {items.map((c) => (
          <Link href={"/explore/?category=" + c.id} key={c.id}>
            <h2>{c.name}</h2>
            <p>{c.description}</p>
            <ArrowRight size={18} />
          </Link>
        ))}
      </div>
    </div>
  );
}
