# Free-first infrastructure review

Reviewed 18 October 2026. No account, paid plan, domain or payment credential was purchased or activated.

- [Cloudflare Pages limits](https://developers.cloudflare.com/pages/platform/limits/): the Free plan currently documents 500 builds/month and 20,000 files. It can host static Next output, not the Go process. Verify terms and actual dashboard limits again before provisioning.
- [Neon PostGIS documentation](https://neon.com/docs/extensions/postgis) confirms extension support. [Neon's 2 October 2026 announcement](https://neon.com/blog/neon-free-plan-1-gb-per-project) states 1 GB/project and 100 Free projects. A promotional or free database is not a replacement for an approved recovery strategy; confirm region, connection, compute, transfer, sleep and restore limits for the actual account before adoption.
- Oracle Always Free requires account/region availability and operational ownership; it is not configured or guaranteed here. An owned small VPS is a future paid option, requiring explicit authorization.
- Public OSM tiles have [usage restrictions](https://operations.osmfoundation.org/policies/tiles/), no SLA, and cannot be bulk-downloaded or presumed unlimited. The directory remains usable without them.

Monitor database size, API/asset transfer, CPU/memory, failures and backup completion. Keep infrastructure portable. Do not silently move from free to paid infrastructure. Until dependable infrastructure and staffing exist, the appropriate label is development/internal demo, not emergency-grade or public production.
