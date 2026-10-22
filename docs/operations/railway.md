# Deploy the existing Railway pilot from GitHub

ReachAid uses the **existing** Railway `reachaid` application service and persistent PostgreSQL/PostGIS database at https://reachaid-production.up.railway.app. Preserve that project, database, domain, runtime credentials and closed-pilot configuration. Never create replacement infrastructure or run bootstrap to repair login. No paid resources or upgrades are authorized.

Deployment runs on GitHub-hosted runners. The workstation needs no Railway CLI, global npm packages, sudo or Docker.

## One-time configuration

In the existing repository's **Settings → Environments → production**, configure:

| Type | Name | Value |
| --- | --- | --- |
| Secret | `RAILWAY_TOKEN` | Railway project token scoped to the existing production environment |
| Variable | `RAILWAY_PROJECT_ID` | Existing project UUID (the dashboard label may still be SmartConvert) |
| Variable | `RAILWAY_ENVIRONMENT_ID` | Existing `production` environment UUID |
| Variable | `RAILWAY_SERVICE_ID` | Existing `reachaid` application UUID, never the database service |

Obtain the scoped token in Railway's project settings. Store it directly in GitHub, never in chat, Git, workflow inputs or logs. Do not supply an account-wide API token or database credentials. The current GitHub connection cannot configure secrets on the owner's behalf.

**Verified 22 October:** [run 39806688134](https://github.com/miikese/ReachAid/actions/runs/39806688134) passed every application/security/container check for merged revision `f728cbe243a1733ef53cd545fc79c4704eee5934`, then stopped before upload because these four values were empty in the deployment job. After configuring them, use **Actions → Deploy production → Run workflow**, choose `main`, and enter that full SHA. This deploys the already reviewed application revision; documentation-only status updates do not need a new application release. A reconnect of Railway's GitHub source is separate from authorization of the Railway app used by this chat.

Retain existing environment protections and required reviewers where supported. Restrict deployment branches to `main`. Inspect any Railway GitHub autodeploy trigger and disable an independent trigger that would deploy before checks, using the existing service settings. Preserve its source connection and runtime settings. The Actions upload replaces an obsolete source pin for that deployment without creating a service.

## Release flow

1. Open or update a PR. `ReachAid checks` runs frontend lint/type/unit/build checks, Go race/integration/vet checks with isolated PostGIS, browser regressions, production dependency audit, secret-pattern scanning, Go vulnerability scanning and container/TLS/restart/restore checks. PR jobs receive no Railway token.
2. Merge only after all checks and applicable reviews pass. A push to `main` starts **Deploy production**, selects its exact full SHA, confirms it belongs to `main`, and reruns the same reusable checks. Environment protections apply before deployment.
3. The production job requires existing target IDs and scoped authorization, installs official `@railway/cli@5.71.0` only in the runner's temporary directory, and verifies the project ID, production environment ID and `reachaid` service ID/name before upload. Missing configuration fails clearly.
4. The frontend and embedded Go release identity come from one manifest in one Docker build. CLI uploads include generated `release-metadata.json`, so Railway needs no `.git` directory. Native GitHub source builds can supply `RAILWAY_GIT_COMMIT_SHA` as a Docker build argument. Runtime variables cannot relabel the compiled backend.
5. After the CLI exits, read-only HTTPS checks poll for up to 15 minutes. Both health endpoints must pass. `/api/v1/version` and `/release.json` must match the selected SHA and `reachaid-<full SHA>` identifier. Login scripts must load with expected HTTPS headers, and anonymous security/admin requests must stay 401. An upload or green build alone is insufficient; inspect the Actions summary and failed step.

The workflow serializes releases and does not cancel a running deployment. It never runs migrations, bootstraps accounts, resets passwords, changes billing, creates infrastructure or opens registration. Existing startup/migration validation remains intact. Schema changes need a separate reviewed migration/recovery procedure.

## Retry and rollback

In **Actions → Deploy production → Run workflow**, choose branch `main`. Leave `revision` empty for the dispatch commit, or supply a full previously merged SHA. Other branches, abbreviated SHAs and revisions outside `main` are rejected. The selected revision is retested; it must include release-manifest support to pass live verification.

For older releases without this support, use the existing Railway dashboard's previous successful deployment, verify health and record its actual deployment ID/source. Do not recreate a database or reset an account as rollback. A code rollback does not reverse schema/data changes. See [backup and restore](backup-and-restore.md).

After live release verification, perform the owner's credentialed sign-in/MFA checks in [login recovery](../production/LOGIN-SECURITY-RECOVERY.md). See [deployment status](../production/DEPLOYMENT-STATUS.md) for measured evidence and outstanding access.

References: [Railway project tokens](https://docs.railway.com/cli/deploying), [explicit CLI deployment targets](https://docs.railway.com/cli/up), [Docker build arguments](https://docs.railway.com/builds/dockerfiles).
