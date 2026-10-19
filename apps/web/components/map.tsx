"use client";
import { useEffect, useRef } from "react";
import type { Service } from "@/lib/api";
export default function ServiceMap({ items }: { items: Service[] }) {
  const el = useRef<HTMLDivElement>(null);
  useEffect(() => {
    let stop = false;
    let map: import("leaflet").Map | undefined;
    import("leaflet").then((L) => {
      if (stop || !el.current) return;
      map = L.map(el.current, {
        center: [7.192, 8.132],
        zoom: 13,
        maxZoom: 19,
      });
      L.tileLayer("https://tile.openstreetmap.org/{z}/{x}/{y}.png", {
        maxZoom: 19,
        attribution:
          '© <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors',
      }).addTo(map);
      const bounds: [number, number][] = [];
      items.forEach((s) => {
        if (s.latitude === null || s.longitude === null) return;
        const point: [number, number] = [s.latitude, s.longitude];
        bounds.push(point);
        const content = document.createElement("a");
        content.href = "/service/?id=" + s.id;
        content.textContent = s.name;
        L.circleMarker(point, { radius: 9, color: "#087e83", fillOpacity: 1 })
          .addTo(map!)
          .bindPopup(content);
      });
      if (bounds.length)
        map.fitBounds(bounds, { padding: [30, 30], maxZoom: 15 });
    });
    return () => {
      stop = true;
      map?.remove();
    };
  }, [items]);
  return (
    <div
      className="service-map"
      ref={el}
      role="region"
      aria-label="Map of public service locations"
    />
  );
}
