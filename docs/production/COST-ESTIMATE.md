# Cost estimate — 20 October 2026

These are planning allowances, not orders or spending authorization. Taxes, exchange rates, local payment availability, domain choice, backup volume and operator time remain unknown. Never silently enable overages.

| Configuration | Expected recurring cost | Material exclusions |
| --- | --- | --- |
| Existing Railway Free pilot | US$0 subscription, within the remaining free credit; current Free credit is $1/month | Not a quote for always-on operation; app/database usage can exhaust credit. Existing retained volume is not an independent backup. No upgrade authorized or enabled. |
| Oracle eligible VM + self-hosted PostGIS + free email quota | Infrastructure can be US$0 within confirmed eligibility | Domain, offsite backup storage if no approved existing repository, maintenance and outage risk; idle reclamation/capacity restrictions |
| Small DE/FI VM + Caddy/PostGIS + free email quota | VM reference €5.49/month before IPv4/tax; budget **€8–15/month** for host, small independent backups and contingency | Domain annual purchase, larger email/database use and operator labor |
| Separate comparable staging VM | Budget another **€6–10/month**, or keep staging on local/eligible free infrastructure | Never share the production database to save this cost |
| Domain | Reserve **US$10–25/year** pending an actual chosen-domain renewal quote | Registration/renewal differences and taxes; no domain selected |
| Resend Free | US$0 up to current 3,000/month and 100/day limits | Quota exhaustion can block recovery; a paid upgrade requires separate approval |

The VM reference is from [Hetzner's official June 2026 table](https://docs.hetzner.com/general/infrastructure-and-availability/price-adjustment/). Email limits are from [Resend pricing](https://resend.com/pricing). Oracle eligibility and reclamation are described in [official Always Free documentation](https://docs.oracle.com/en-us/iaas/Content/FreeTier/freetier_topic-Always_Free_Resources.htm). The domain and combined ranges are explicit budget assumptions rather than supplier quotations.

Do not assume the Neon free allowance covers continuous database operation; see `HOSTING-COMPARISON.md`. Set provider spending caps where available and record owner approval before any billable resource is created.
