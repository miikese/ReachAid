"use client";
import Link from "next/link";
import {
  ArrowUpRight,
  ShieldCheck,
  Clock3,
  MapPin,
  Accessibility,
  ArrowRight,
  Info,
} from "lucide-react";
import { trustLabels, date, type Service } from "@/lib/api";
export function TrustBadge({ status }: { status: string }) {
  return (
    <span className={"trust-badge trust-" + status}>
      {status === "verified" ? (
        <ShieldCheck size={13} />
      ) : status === "needs-reconfirmation" ? (
        <Clock3 size={13} />
      ) : (
        <Info size={13} />
      )}{" "}
      {trustLabels[status] || "Not confirmed"}
    </span>
  );
}
export function ServiceCard({ item }: { item: Service }) {
  return (
    <article className="service-card">
      <div className="card-top">
        <span className="service-category">
          {item.category.replaceAll("-", " ")}
        </span>
        {item.is_demo && <span className="demo-tag">DEMO</span>}
      </div>
      <TrustBadge status={item.trust_status} />
      <h3>
        <Link href={"/service/?id=" + item.id}>{item.name}</Link>
      </h3>
      <p className="service-org">{item.organization}</p>
      <p className="service-location">
        <MapPin size={14} />
        {item.city}, {item.state}
      </p>
      <p className="service-description">{item.description}</p>
      <div className="service-facts">
        <span>
          {item.cost === "free" && item.trust_status === "verified"
            ? "No-cost service information"
            : "Contact to confirm fees"}
        </span>
        {item.accessibility.includes("step-free") && (
          <span>
            <Accessibility size={13} />
            Step-free reported
          </span>
        )}
      </div>
      <div className="service-card-bottom">
        <small>Reviewed: {date(item.last_verified_at)}</small>
        <Link aria-label={"View " + item.name} href={"/service/?id=" + item.id}>
          <ArrowUpRight size={20} />
        </Link>
      </div>
    </article>
  );
}
export function Empty({
  title = "A helpful connection starts with accurate information.",
  children,
}: {
  title?: string;
  children?: React.ReactNode;
}) {
  return (
    <div className="empty-state">
      <span className="empty-icon">
        <MapPin size={26} />
      </span>
      <h2>{title}</h2>
      <p>
        {children ||
          "No published services match these filters yet. Try another area or broaden your search."}
      </p>
      <Link className="text-link" href="/providers/join/">
        Help build the directory <ArrowRight size={15} />
      </Link>
    </div>
  );
}
export function Notice({
  children,
  error = false,
}: {
  children: React.ReactNode;
  error?: boolean;
}) {
  return (
    <div
      className={error ? "notice error" : "notice"}
      role={error ? "alert" : "status"}
    >
      {children}
    </div>
  );
}
