"use client";
import { useEffect, useState } from "react";
import Link from "next/link";
import { api } from "@/lib/api";
import { Notice, Empty } from "./services";
export default function Organizations() {
  const [items, setItems] = useState<Record<string, string>[]>([]),
    [error, setError] = useState(""),
    [ready, setReady] = useState(false);
  useEffect(() => {
    api<{ items: Record<string, string>[] }>("organizations")
      .then((d) => setItems(d.items))
      .catch((e) => setError(e.message))
      .finally(() => setReady(true));
  }, []);
  return (
    <div className="container content-page">
      <p className="eyebrow">PEOPLE BEHIND THE SERVICES</p>
      <h1>Community organizations.</h1>
      <p>Organizations with published service information in the directory.</p>
      {error && <Notice error>{error}</Notice>}
      <div className="record-list">
        {items.map((o) => (
          <article key={o.id}>
            <h2>{o.name}</h2>
            <p>{o.description}</p>
            {o.website && (
              <a
                className="text-link"
                href={o.website}
                rel="noreferrer"
                target="_blank"
              >
                Organization website ↗
              </a>
            )}
          </article>
        ))}
      </div>
      {ready && !items.length && !error && (
        <Empty title="A community takes time to build.">
          Organizations appear here once their service information is reviewed
          and published.
        </Empty>
      )}
      <Link className="button" href="/providers/join/">
        Register your organization →
      </Link>
    </div>
  );
}
