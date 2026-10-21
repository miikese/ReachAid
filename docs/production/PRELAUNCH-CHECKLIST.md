# Release gates

No checked box below is implied by a successful build or a pushed branch. Record operator, date and evidence for every gate.

## A. Staging

- [ ] Final branch CI passes, including actual production container startup/TLS/restart/restore checks.
- [ ] Dedicated staging host/database, bound `staging`; no demo fixtures or production credentials.
- [ ] Exact origin, secure cookies/CSRF, trusted proxy addresses and least-privilege runtime role checked externally.
- [ ] MFA enrollment/recovery and 15-minute privileged password reauthentication exercised.
- [ ] Real sender credentials/domain and verification/recovery inbox delivery confirmed before registration opens.
- [ ] Invites, recipient-consented reviewed transfer, appeals and organization isolation tested on staged infrastructure.

## B. Real-data pilot

- [ ] Permanent approved host, persisted PostGIS data, stable domain, working public TLS and restart behavior.
- [ ] Separate production database bound `production`, empty before genuine onboarding; fictional data cannot enter search.
- [ ] At least the initial subset of genuine Otukpo facilities independently checked; no invented contacts, availability, reviews or partnerships.
- [ ] Registry/data reuse permission recorded, or independently authorized manual onboarding only.
- [ ] Trust Passport field scope/freshness and current availability understood by testers.
- [ ] Real email verification, reset, single-use/expiry, delivery failures and all-device invalidation exercised.
- [ ] Independent account/organization security review; no reviewer self-approval, transfer takeover or evidence exposure.
- [ ] External availability/TLS alerting and accountable human recipients tested.
- [ ] Offsite encrypted backup, complete restore drill, runtime grant review and previous-release rollback drill completed.
- [ ] Actual privacy/controller/contact, retention, provider terms, correction and incident policies approved by owner and qualified reviewer.
- [ ] Rights/deletion requests, disputes and safety complaints can be staffed and handled.
- [ ] Controlled pilot findings recorded honestly and material issues resolved.
- [ ] Owner explicitly approves limited real-data pilot access.

## C. General public launch

- [ ] Pilot findings support broader release; critical errors resolved and retested.
- [ ] Sustainable hosting/email/backup budget and quotas approved.
- [ ] Responsible primary/backup operator and verified-data refresh capacity available.
- [ ] All applicable privacy/legal and security issues reviewed with evidence.
- [ ] Final public notice explains that ReachAid supplies service information, not medical treatment or emergency response.
- [ ] Owner explicitly approves public publication/advertising. Never auto-deploy or merge an unreviewed/failing branch.
