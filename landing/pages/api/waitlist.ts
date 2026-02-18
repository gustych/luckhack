import type { NextApiRequest, NextApiResponse } from "next";
import { neon } from "@neondatabase/serverless";

const BLOCKLIST = new Set([
  "gmail.com", "hotmail.com", "yahoo.com", "outlook.com",
  "gmx.ch", "bluewin.ch", "icloud.com", "live.com", "msn.com",
]);

const SWISS_UNI_DOMAINS = new Set([
  "ethz.ch", "students.ethz.ch",
  "epfl.ch",
  "uzh.ch", "students.uzh.ch",
  "unibe.ch", "students.unibe.ch",
  "unibas.ch", "stud.unibas.ch",
  "unifr.ch", "etu.unifr.ch",
  "unige.ch", "etu.unige.ch",
  "unil.ch",
  "usi.ch", "student.usi.ch",
  "zhaw.ch", "students.zhaw.ch",
  "fhnw.ch", "students.fhnw.ch",
  "bfh.ch", "students.bfh.ch",
  "ost.ch", "students.ost.ch",
  "supsi.ch", "student.supsi.ch",
  "hslu.ch", "stud.hslu.ch",
  "hes-so.ch", "heia-fr.ch", "heig-vd.ch", "he-arc.ch", "hevs.ch",
]);

function isSchoolEmail(email: string): boolean {
  const domain = email.split("@")[1]?.toLowerCase();
  if (!domain) return false;
  if (BLOCKLIST.has(domain)) return false;
  if (domain.endsWith(".edu")) return true;
  return SWISS_UNI_DOMAINS.has(domain);
}

function isValidEmail(email: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email);
}

export default async function handler(req: NextApiRequest, res: NextApiResponse) {
  if (req.method !== "POST") {
    return res.status(405).json({ error: "Method not allowed" });
  }

  const { email } = req.body;
  if (!email || typeof email !== "string") {
    return res.status(400).json({ error: "Email is required" });
  }

  const normalizedEmail = email.trim().toLowerCase();

  if (!isValidEmail(normalizedEmail)) {
    return res.status(400).json({ error: "Invalid email format" });
  }

  if (!isSchoolEmail(normalizedEmail)) {
    return res.status(400).json({ error: "Use your university email (e.g. name@students.uzh.ch)" });
  }

  const sql = neon(process.env.DATABASE_URL!);

  await sql`
    CREATE TABLE IF NOT EXISTS waitlist (
      id SERIAL PRIMARY KEY,
      email TEXT UNIQUE NOT NULL,
      created_at TIMESTAMPTZ DEFAULT NOW()
    )
  `;

  try {
    const result = await sql`
      INSERT INTO waitlist (email) VALUES (${normalizedEmail})
      RETURNING id
    `;
    const count = await sql`SELECT COUNT(*) AS count FROM waitlist`;
    return res.status(200).json({ success: true, position: Number(count[0].count) });
  } catch (err: any) {
    if (err?.code === "23505") {
      return res.status(409).json({ error: "Email already registered" });
    }
    throw err;
  }
}
