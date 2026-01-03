import type { NextApiRequest, NextApiResponse } from "next";
import fs from "fs";
import path from "path";

const DATA_FILE = path.join(process.cwd(), "data", "waitlist.json");

interface WaitlistEntry {
  email: string;
  createdAt: string;
  ip?: string;
}

function readWaitlist(): WaitlistEntry[] {
  try {
    if (!fs.existsSync(DATA_FILE)) {
      return [];
    }
    const data = fs.readFileSync(DATA_FILE, "utf8");
    return JSON.parse(data);
  } catch {
    return [];
  }
}

function writeWaitlist(entries: WaitlistEntry[]): void {
  const dir = path.dirname(DATA_FILE);
  if (!fs.existsSync(dir)) {
    fs.mkdirSync(dir, { recursive: true });
  }
  fs.writeFileSync(DATA_FILE, JSON.stringify(entries, null, 2));
}

function isValidEmail(email: string): boolean {
  const re = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
  return re.test(email);
}

export default function handler(req: NextApiRequest, res: NextApiResponse) {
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

  const waitlist = readWaitlist();

  // Check for duplicate
  if (waitlist.some((entry) => entry.email === normalizedEmail)) {
    return res.status(409).json({ error: "Email already registered" });
  }

  // Add new entry
  const newEntry: WaitlistEntry = {
    email: normalizedEmail,
    createdAt: new Date().toISOString(),
    ip: (req.headers["x-forwarded-for"] as string)?.split(",")[0] || req.socket.remoteAddress,
  };

  waitlist.push(newEntry);
  writeWaitlist(waitlist);

  return res.status(200).json({
    success: true,
    message: "Successfully joined the waitlist",
    position: waitlist.length
  });
}
