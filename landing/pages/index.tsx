import fs from "fs";
import path from "path";
import Head from "next/head";
import { useEffect } from "react";

type LandingProps = {
  css: string;
  body: string;
  script: string;
};

export default function LandingPage({ css, body, script }: LandingProps) {
  useEffect(() => {
    if (!script) return;
    if (typeof window === "undefined") return;
    const w = window as typeof window & { __luckhackLandingInit?: boolean };
    if (w.__luckhackLandingInit) return;
    try {
      // Run the legacy inline script against the injected DOM.
      // eslint-disable-next-line no-new-func
      new Function(script)();
      w.__luckhackLandingInit = true;
    } catch (err) {
      console.error("Failed to initialize landing interactions", err);
    }
  }, [script]);

  return (
    <>
      <Head>
        <title>LuckHack — Statistik Stipendium für Schweizer Studierende</title>
        <meta
          name="description"
          content="Löse Statistik Aufgaben in einem SSH Terminal und gewinne CHF 1500 pro Semester für dein Studium. Für Studierende an Schweizer Universitäten und Fachhochschulen."
        />
        <meta property="og:description" content="ffu yhpxunpx.pu" />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <style dangerouslySetInnerHTML={{ __html: css }} />
      </Head>
      <div dangerouslySetInnerHTML={{ __html: body }} />
    </>
  );
}

export async function getStaticProps() {
  const htmlPath = path.join(process.cwd(), "luckhack_landing.html");
  const raw = await fs.promises.readFile(htmlPath, "utf8");

  const cssMatch = raw.match(/<style>([\s\S]*?)<\/style>/i);
  const bodyMatch = raw.match(/<body[^>]*>([\s\S]*?)<\/body>/i);
  const scriptMatch = raw.match(/<script>([\s\S]*?)<\/script>/i);

  return {
    props: {
      css: cssMatch?.[1] ?? "",
      body: bodyMatch?.[1]?.trim() ?? "",
      script: scriptMatch?.[1] ?? ""
    }
  };
}
