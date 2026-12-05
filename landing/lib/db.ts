import postgres from "postgres";

let client: postgres.Sql | null = null;

/** Shared Postgres client, created on first use so builds need no DATABASE_URL. */
export function db(): postgres.Sql {
  if (!client) {
    client = postgres(process.env.DATABASE_URL!, {
      max: 5,
      // Quiet "relation already exists" notices from CREATE TABLE IF NOT EXISTS.
      onnotice: () => {},
    });
  }
  return client;
}
