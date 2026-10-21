"use client";
import { useEffect, useState } from "react";
import Link from "next/link";
import {
  ArrowRight,
  MapPin,
  Search,
  Stethoscope,
  HeartHandshake,
  Droplets,
  GraduationCap,
  Scale,
  House,
  ShieldCheck,
  Route,
  Check,
  ArrowUpRight,
  Sprout,
  Plus,
} from "lucide-react";
import { api, type Service, query } from "@/lib/api";
import { ServiceCard, Empty } from "./services";
import { useApp } from "./shell";
const categories = [
  {
    id: "healthcare",
    label: "Healthcare",
    sub: "Care for you & your family",
    icon: Stethoscope,
  },
  {
    id: "food",
    label: "Food & essentials",
    sub: "Support for everyday needs",
    icon: HeartHandshake,
  },
  {
    id: "water-sanitation",
    label: "Water & sanitation",
    sub: "Safer, healthier communities",
    icon: Droplets,
  },
  {
    id: "education",
    label: "Education & skills",
    sub: "Open up new possibilities",
    icon: GraduationCap,
  },
  {
    id: "legal",
    label: "Legal support",
    sub: "Understand your options",
    icon: Scale,
  },
  {
    id: "shelter",
    label: "Housing & shelter",
    sub: "Information on safe support",
    icon: House,
  },
];
export function SearchForm({
  initial = "",
  city = "Otukpo",
}: {
  initial?: string;
  city?: string;
}) {
  return (
    <form className="search-form" action="/explore/">
      <label>
        <Search size={22} />
        <span className="sr-only">What support are you looking for?</span>
        <input
          name="q"
          defaultValue={initial}
          placeholder="What kind of help do you need?"
          maxLength={150}
        />
      </label>
      <label className="location-input">
        <MapPin size={20} />
        <span className="sr-only">City or area</span>
        <input
          name="city"
          defaultValue={city}
          placeholder="City or area"
          maxLength={100}
        />
      </label>
      <button className="button" type="submit">
        Find support <ArrowRight size={18} />
      </button>
    </form>
  );
}
export default function Home() {
  const { config, user } = useApp();
  const controlled =
    !!config &&
    ["staging", "production"].includes(config.release) &&
    config.release_state !== "public";
  const admitted =
    !!user &&
    user.email_verified &&
    !user.password_change_required &&
    (user.pilot_access ||
      ["super_admin", "admin", "verification_officer", "moderator"].includes(
        user.role,
      ));
  const [items, setItems] = useState<Service[] | null>(null),
    [error, setError] = useState(false);
  useEffect(() => {
    if (!config || (controlled && !admitted)) return;
    let active = true;
    api<{ items: Service[] }>(
      "services?" + query({ category: "healthcare", city: "Otukpo", limit: 3 }),
    )
      .then((d) => {
        if (active) {
          setItems(d.items);
          setError(false);
        }
      })
      .catch(() => {
        if (active) setError(true);
      });
    return () => {
      active = false;
    };
  }, [config, controlled, admitted, user?.id]);
  return (
    <>
      <section className="home-hero container">
        <div className="hero-copy">
          <p className="eyebrow">
            <span className="little-line" />
            EVERY COMMUNITY DESERVES A WAY FORWARD
          </p>
          <h1>
            The right help
            <br />
            shouldn’t be
            <br />
            <em>hard to find.</em>
          </h1>
          <p className="hero-description">
            Find essential services. Understand your options.
            <br className="desktop-break" /> Take your next step with
            information you can trust.
          </p>
          <div className="hero-assurance">
            <span>
              <Check size={14} />
              Free to explore
            </span>
            <span>
              <Check size={14} />
              {controlled ? "Approved pilot accounts" : "No account needed"}
            </span>
            <span>
              <Check size={14} />
              Your privacy matters
            </span>
          </div>
        </div>
        <div
          className="path-visual"
          aria-label="Find a clearer path to local support"
        >
          <div className="visual-grid" />
          <div className="visual-top">
            <span className="live-dot" />A LITTLE CLARITY GOES A LONG WAY
            <span>01 — 03</span>
          </div>
          <svg
            className="path-line"
            viewBox="0 0 440 330"
            fill="none"
            aria-hidden="true"
          >
            <path
              d="M36 232C125 232 65 90 183 90s90 164 161 164 24-91 69-91"
              stroke="#cddfd7"
              strokeWidth="32"
            />
            <path
              d="M36 232C125 232 65 90 183 90s90 164 161 164 24-91 69-91"
              stroke="#087e83"
              strokeWidth="2"
              strokeDasharray="4 8"
            />
            <circle cx="36" cy="232" r="8" fill="#ef795d" />
            <circle cx="413" cy="163" r="8" fill="#087e83" />
          </svg>
          <div className="path-note note-one">
            <div className="visual-icon">
              <HeartHandshake size={23} />
            </div>
            <div>
              <small>START WITH WHAT YOU NEED</small>
              <strong>A little support.</strong>
              <span>Every question is a good place to start.</span>
            </div>
          </div>
          <div className="path-note note-two">
            <div className="visual-icon teal">
              <ShieldCheck size={22} />
            </div>
            <div>
              <small>KNOW WHAT TO EXPECT</small>
              <strong>Information with context.</strong>
              <span>Clear sources. Visible review dates.</span>
            </div>
          </div>
          <div className="path-note note-three">
            <MapPin size={20} />
            <span>Your next step, closer.</span>
            <ArrowUpRight size={19} />
          </div>
          <div className="visual-bottom">
            <span>BUILT AROUND PEOPLE.</span>
            <Sprout size={25} />
            <span>ROOTED IN COMMUNITY.</span>
          </div>
        </div>
      </section>
      <section className="hero-search container">
        <SearchForm />
        <div className="search-meta">
          <span>
            <MapPin size={13} />
            Starting in Otukpo, Benue State
          </span>
          <span>
            Not sure where to start?{" "}
            <Link href="/help-path/">
              Let HelpPath guide you <ArrowUpRight size={13} />
            </Link>
          </span>
        </div>
      </section>
      <section className="category-section container">
        <div className="section-heading">
          <div>
            <p className="eyebrow">WHAT WOULD MAKE TODAY EASIER?</p>
            <h2>A place to begin.</h2>
          </div>
          <Link className="text-link" href="/categories/">
            All categories <ArrowRight size={16} />
          </Link>
        </div>
        <div className="category-grid">
          {categories.map(({ id, label, sub, icon: Icon }, i) => (
            <Link
              key={id}
              className={"category-tile category-" + i}
              href={"/explore/?category=" + id + "&city=Otukpo"}
            >
              <Icon size={25} strokeWidth={1.6} />
              <strong>{label}</strong>
              <span>{sub}</span>
              <ArrowUpRight className="category-arrow" size={17} />
            </Link>
          ))}
        </div>
        <p className="category-footnote">
          We’re building the directory carefully, starting with healthcare.
          Other categories will follow after the healthcare pilot is reviewed.
        </p>
      </section>
      <section className="helppath-strip container">
        <div className="path-glyph">
          <Route size={32} />
        </div>
        <div>
          <p className="eyebrow">MEET HELPPATH</p>
          <h2>You don’t have to know all the answers.</h2>
          <p>
            A few simple questions. Relevant options. A clearer place to start.
          </p>
        </div>
        <Link className="button" href="/help-path/">
          Help me find my way <ArrowRight size={17} />
        </Link>
      </section>
      <section className="spotlight-section container">
        <div className="section-heading">
          <div>
            <p className="eyebrow">LOCAL INFORMATION, USEFUL CONNECTIONS</p>
            <h2>Explore care in your community.</h2>
          </div>
          <Link
            className="text-link"
            href="/explore/?category=healthcare&city=Otukpo"
          >
            Explore healthcare <ArrowRight size={16} />
          </Link>
        </div>
        {controlled && !admitted ? (
          <Empty title="A careful start for local care.">
            Directory access is currently limited to accounts approved by the
            operator. Public access will open after onboarding and launch
            checks.{" "}
            {user?.password_change_required ? (
              <Link href="/dashboard/security/">Finish your account setup</Link>
            ) : !user ? (
              <Link href="/login/?next=/">Sign in with your pilot account</Link>
            ) : (
              "Ask the operator to review your pilot access."
            )}
          </Empty>
        ) : error ? (
          <Empty title="The directory is taking a moment.">
            Check your connection and <Link href="/">reload the page</Link> to
            try again.
          </Empty>
        ) : items === null ? (
          <div
            className="service-grid"
            aria-label="Loading services"
            aria-busy="true"
          >
            {[1, 2, 3].map((n) => (
              <div key={n} className="skeleton-card" />
            ))}
          </div>
        ) : items.length ? (
          <div className="service-grid">
            {items.map((item) => (
              <ServiceCard key={item.id} item={item} />
            ))}
          </div>
        ) : (
          <Empty title="We’re starting with the facts.">
            The first real listings will appear here after local onboarding and
            review. There are no published facilities in this area yet.
          </Empty>
        )}
      </section>
      <section className="trust-section">
        <div className="container trust-layout">
          <div>
            <p className="eyebrow">CLARITY IS A FORM OF CARE</p>
            <h2>
              Trust isn’t a badge.
              <br />
              It’s a process.
            </h2>
            <p>
              Knowing where information comes from matters. Every service has a
              Trust Passport, so you can make a more informed next step.
            </p>
            <Link className="text-link" href="/trust-and-verification/">
              Understand our verification process <ArrowUpRight size={16} />
            </Link>
          </div>
          <div className="trust-steps">
            {[
              {
                title: "See what’s been checked.",
                text: "A visible status explains whether a listing has been independently reviewed.",
              },
              {
                title: "Know how recent it is.",
                text: "Review dates and reconfirmation reminders make ageing information visible.",
              },
              {
                title: "Help keep it accurate.",
                text: "Spot a mistake? Send a private correction for a moderator to review.",
              },
            ].map((s, i) => (
              <div key={s.title}>
                <span>0{i + 1}</span>
                <div>
                  <h3>{s.title}</h3>
                  <p>{s.text}</p>
                </div>
                <Plus size={16} />
              </div>
            ))}
          </div>
        </div>
      </section>
    </>
  );
}
