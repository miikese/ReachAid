import Link from "next/link";
import { ArrowRight, ShieldCheck, Building2, HandHeart } from "lucide-react";
const articles: Record<
  string,
  {
    eyebrow: string;
    title: string;
    intro: string;
    sections: [string, string][];
  }
> = {
  about: {
    eyebrow: "BUILT AROUND PEOPLE",
    title: "A clearer connection to local support.",
    intro:
      "ReachAid is a community service directory being developed to make essential-service information easier to find and understand.",
    sections: [
      [
        "Starting locally, learning carefully.",
        "Our first intended community is Otukpo, Benue State, Nigeria, with healthcare as the launch focus. Wider categories are a framework for future coverage, not a claim of nationwide availability.",
      ],
      [
        "The information behind the connection.",
        "We separate a service, its organization, and the evidence supporting its information. Review dates, sources and corrections help make reliability understandable.",
      ],
      [
        "A directory with clear limits.",
        "ReachAid is not an emergency service, a medical adviser, a government authority, or a guarantee of assistance. Contact providers directly to confirm details.",
      ],
    ],
  },
  "how-it-works": {
    eyebrow: "YOUR NEXT STEP",
    title: "Find. Understand. Connect.",
    intro:
      "You can explore without creating an account or sharing your precise location.",
    sections: [
      [
        "01 · Start with what you need.",
        "Search by service, category and area. HelpPath offers a few simple filters when you are not sure where to start.",
      ],
      [
        "02 · Check the Trust Passport.",
        "Read the listing’s verification status, source category and review dates. Unknown information stays visibly unknown.",
      ],
      [
        "03 · Confirm with the organization.",
        "Use a confirmed contact channel when available. Check opening hours, cost and eligibility before making a journey.",
      ],
      [
        "04 · Help keep information useful.",
        "Report a factual correction from the service page. Moderators review it privately; a report does not automatically change a listing.",
      ],
    ],
  },
  "trust-and-verification": {
    eyebrow: "OUR INFORMATION PROMISE",
    title: "Show the evidence. Explain the limits.",
    intro:
      "Every listing has a Trust Passport. A provider’s ownership claim never makes a listing verified.",
    sections: [
      [
        "Not yet verified & under review.",
        "Unverified information has not completed independent review. Under review means evidence is in the queue; it is not an endorsement.",
      ],
      [
        "Verified information.",
        "An independent authorized reviewer has documented a review and its sources. The badge applies to recorded information, not clinical quality or guaranteed availability. Confidential evidence remains private.",
      ],
      [
        "Needs reconfirmation.",
        "Information ages. The initial review policy is 90 days, configurable by the operator. Expired verification is shown as needing reconfirmation. Hours and live availability still require direct confirmation.",
      ],
      [
        "Disputes & corrections.",
        "Community reports enter a private queue. Reviewers record their reasoning and decisions in an append-only audit trail. Repeated reports raise attention, not factual certainty.",
      ],
    ],
  },
  privacy: {
    eyebrow: "YOUR PRIVACY MATTERS",
    title: "Only what we need. Clear choices.",
    intro:
      "This development notice describes implemented controls. Qualified legal and privacy review is required before a public community pilot.",
    sections: [
      [
        "Explore without an account.",
        "Basic searches do not require a name or email. Precise location is optional and is used only for the search request. Individual search histories are not collected. Mapping connects to an external tile provider only after you choose Map.",
      ],
      [
        "When you create an account.",
        "We store your name, email, password hash, sessions, saved listings and submitted reports. Cookies are HttpOnly. Account data and referral records are excluded from offline caches.",
      ],
      [
        "Control your data.",
        "Export your account data or request deletion from Dashboard → Privacy. Organization owners must arrange an ownership transfer before deleting. Moderation audit records are retained with pseudonymous identifiers for accountability.",
      ],
      [
        "Optional offline access.",
        "You may choose to cache previously viewed public service information on this device. It may be stale. Disable the option to clear the cache. Search queries and private records are not cached.",
      ],
      [
        "Remembering your sign-in email.",
        "The optional Remember my email setting saves your email on this device. Uncheck it on the sign-in page to remove the saved email. Password saving is managed by your browser’s password manager; ReachAid does not store passwords in browser storage.",
      ],
      [
        "Retention & launch review.",
        "Session and token expiry are enforced at access time. Operator cleanup removes expired credentials and terminal mail jobs older than seven days. Audit and organizational evidence retention and lawful bases need owner and legal approval before real personal data is onboarded.",
      ],
    ],
  },
  terms: {
    eyebrow: "CLEAR EXPECTATIONS",
    title: "Useful information. Responsible use.",
    intro:
      "ReachAid provides directory information. It does not dispatch emergency responders, diagnose conditions or promise assistance.",
    sections: [
      [
        "Confirm before you travel.",
        "Services, availability, fees, eligibility and opening hours may change. A review badge is a record of an information review, not a guarantee.",
      ],
      [
        "Contribute carefully.",
        "Submit accurate, relevant information. Do not share patient information, government IDs, protected locations, personal accusations or confidential documents. Abuse and deliberate misinformation may be restricted.",
      ],
      [
        "Development release.",
        "Demo records are fictional and unsuitable for real assistance. The public production release depends on field verification, legal review, operational capacity and recovery testing. These draft terms require qualified review before launch.",
      ],
    ],
  },
  accessibility: {
    eyebrow: "A WAY FOR EVERYONE",
    title: "Designed to make the next step easier.",
    intro:
      "Our target is WCAG 2.2 AA. We are testing toward it and do not claim formal certification.",
    sections: [
      [
        "Use your keyboard.",
        "Skip navigation, visible focus, labelled fields, semantic headings and keyboard-friendly controls support navigation without a mouse.",
      ],
      [
        "Choose the experience you need.",
        "Use the text-based directory independently of maps. Light and dark themes, responsive layouts and reduced-motion support are included. Browser zoom and system font settings remain available.",
      ],
      [
        "Help us improve.",
        "Accessibility observations are part of the pilot evaluation. For an inaccurate accessibility detail on a service, submit a private correction from that listing.",
      ],
    ],
  },
  contact: {
    eyebrow: "KEEP THE CONVERSATION USEFUL",
    title: "A better directory starts with listening.",
    intro:
      "ReachAid is in development. A staffed public contact and incident channel must be established before community launch.",
    sections: [
      [
        "Correct service information.",
        "Open the relevant service and select Report an issue. Your factual report goes to the moderation queue without publishing your personal information.",
      ],
      [
        "Organizations and partners.",
        "Create an account and use the organization workspace to prepare a service draft. No fees are charged in this development release.",
      ],
      [
        "Urgent needs.",
        "ReachAid cannot receive emergency requests or dispatch help. Contact an appropriate local authorized service directly. We do not publish unverified emergency numbers.",
      ],
    ],
  },
  partners: {
    eyebrow: "BETTER TOGETHER",
    title: "Local knowledge makes information useful.",
    intro:
      "Community organizations can help test the directory, identify information gaps, and support responsible onboarding.",
    sections: [
      [
        "Start with a defined community.",
        "Our proposed pilot begins in Otukpo. The aim is to onboard 30–50 actual facilities only after source checks, permissions and field confirmation. This is a target, not a claim of existing coverage.",
      ],
      [
        "Learn without exposing people.",
        "Needs Radar starts with aggregate directory coverage. Small groups are suppressed; individual histories and precise personal locations are not published.",
      ],
      [
        "Referrals come later.",
        "Referral workflows are disabled until consent, authorized recipients, confidentiality, retention and review controls are ready. No sensitive referral details should be submitted to this version.",
      ],
    ],
  },
};
export function Information({ page }: { page: string }) {
  const article = articles[page] || articles.about;
  return (
    <div className="container content-page information-page">
      <p className="eyebrow">{article.eyebrow}</p>
      <h1>{article.title}</h1>
      <p className="information-intro">{article.intro}</p>
      <div className="information-body">
        {article.sections.map(([title, body]) => (
          <section key={title}>
            <h2>{title}</h2>
            <p>{body}</p>
          </section>
        ))}
      </div>
      <Link className="button secondary" href="/explore/">
        Explore service information <ArrowRight size={16} />
      </Link>
    </div>
  );
}
export function Join() {
  return (
    <div className="container content-page join-page">
      <p className="eyebrow">FOR PROVIDERS & COMMUNITY ORGANIZATIONS</p>
      <h1>
        Your work matters.
        <br />
        Help people find it.
      </h1>
      <p className="information-intro">
        Prepare clear, useful information about your services. Our independent
        review process helps people understand what they can rely on.
      </p>
      <div className="join-grid">
        {[
          [
            Building2,
            "Create a private organization draft.",
            "Verify your email and describe your organization. No claim is automatically accepted as proof.",
          ],
          [
            HandHeart,
            "Explain the service you provide.",
            "Add eligibility, safe public location and confirmed contact information. Unknown details can stay unknown.",
          ],
          [
            ShieldCheck,
            "Submit sources for independent review.",
            "A reviewer outside your organization checks the evidence and documents a decision.",
          ],
        ].map(([Icon, title, text]) => {
          const I = Icon as typeof Building2;
          return (
            <article key={String(title)}>
              <I size={30} />
              <h2>{String(title)}</h2>
              <p>{String(text)}</p>
            </article>
          );
        })}
      </div>
      <div className="button-row">
        <Link className="button" href="/register/">
          Create an account <ArrowRight size={16} />
        </Link>
        <Link className="button secondary" href="/provider/">
          Open organization workspace
        </Link>
      </div>
      <p className="muted">
        Already listed? Organization ownership transfers require an independent
        operator review. Do not create a duplicate to claim an existing entry.
      </p>
    </div>
  );
}
