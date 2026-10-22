import { readFile, writeFile } from "node:fs/promises";

// A CLI upload has no .git directory in Railway's build context. CI stamps the
// reviewed revision into this file before upload; GitHub source builds use ARGs.
const previous = JSON.parse(await readFile("release-metadata.json", "utf8"));
const gitSHA =
  process.env.SOURCE_REVISION ||
  (previous.git_sha !== "unknown"
    ? previous.git_sha
    : process.env.RAILWAY_GIT_COMMIT_SHA || "unknown");
const releaseID = gitSHA !== "unknown" ? `reachaid-${gitSHA}` : "development";
if (
  !/^(?:[0-9a-f]{40}|unknown)$/.test(gitSHA) ||
  !/^[A-Za-z0-9._-]{1,120}$/.test(releaseID)
)
  throw new Error(
    "Invalid public release metadata; expected a full Git SHA and a safe release identifier.",
  );
const manifest =
  JSON.stringify({ git_sha: gitSHA, release_id: releaseID }) + "\n";
await writeFile("release-metadata.json", manifest);
await writeFile("apps/web/public/release.json", manifest);
