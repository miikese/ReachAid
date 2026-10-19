import type { Metadata, Viewport } from "next";
import { Shell } from "@/components/shell";
import "leaflet/dist/leaflet.css";
import "./globals.css";
export const metadata: Metadata = {
  title: {
    default: "ReachAid — Find help. Build hope.",
    template: "%s | ReachAid",
  },
  description:
    "Find essential-service information, understand its sources, and connect with your community. Starting with Otukpo, Nigeria.",
  manifest: "/manifest.webmanifest",
  icons: { icon: "/favicon.svg", apple: "/icon-192.png" },
};
export const viewport: Viewport = {
  width: "device-width",
  initialScale: 1,
  themeColor: "#087E83",
};
export default function Layout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>
        <Shell>{children}</Shell>
      </body>
    </html>
  );
}
