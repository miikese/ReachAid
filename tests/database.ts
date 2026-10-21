import { execFileSync } from "node:child_process";

export function isolatedSQL(statement: string) {
  const database = new URL(
    process.env.DATABASE_URL || "postgres://invalid/none",
  );
  if (process.env.APP_ENV !== "test" || !database.pathname.includes("test"))
    throw new Error("Refusing fixture SQL outside an isolated test database");
  return execFileSync("psql", ["-v", "ON_ERROR_STOP=1", "-c", statement], {
    env: {
      ...process.env,
      PGHOST: database.hostname,
      PGPORT: database.port || "5432",
      PGDATABASE: decodeURIComponent(database.pathname.slice(1)),
      PGUSER: decodeURIComponent(database.username),
      PGPASSWORD: decodeURIComponent(database.password),
      PGSSLMODE: database.searchParams.get("sslmode") || "prefer",
    },
    encoding: "utf8",
  });
}
