# ADR 001 — Static Next.js + same-origin Go

Accepted for the development increment. Next.js static export builds known page shells; mutable directory data comes from Go. Service links use `/service/?id=UUID`, compatible with records created after deployment. The deployment must route both pages and API through one public origin; cross-origin cookie hacks are rejected.

Tradeoffs: no request-time service-specific SEO or server-rendered directory data. The local full-stack workflow builds the frontend before running Go. Future SSR can be evaluated without changing the API or directory storage.

Reference: [Next.js static export documentation](https://nextjs.org/docs/app/guides/static-exports). Static export cannot supply request-dependent route handlers or server actions.
