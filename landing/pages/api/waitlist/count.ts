import type { NextApiRequest, NextApiResponse } from "next";
import fs from "fs";
import path from "path";

const DATA_FILE = path.join(process.cwd(), "data", "waitlist.json");

export default function handler(req: NextApiRequest, res: NextApiResponse) {
  if (req.method !== "GET") {
    return res.status(405).json({ error: "Method not allowed" });
  }

  try {
    if (!fs.existsSync(DATA_FILE)) {
      return res.status(200).json({ count: 0 });
    }
    const data = fs.readFileSync(DATA_FILE, "utf8");
    const waitlist = JSON.parse(data);
    return res.status(200).json({ count: Array.isArray(waitlist) ? waitlist.length : 0 });
  } catch {
    return res.status(200).json({ count: 0 });
  }
}
