import Head from "next/head";
import Link from "next/link";

export default function AGB() {
  return (
    <>
      <Head>
        <title>AGB — LuckHack Stipendium Challenge</title>
        <meta name="description" content="Allgemeine Geschäftsbedingungen der LuckHack Stipendium Challenge." />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
      </Head>
      <div style={{
        minHeight: "100vh",
        background: "#060a07",
        color: "rgba(208, 255, 227, 0.92)",
        fontFamily: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, 'Liberation Mono', 'Courier New', monospace",
        fontVariantNumeric: "tabular-nums",
      }}>
        <header style={{
          borderBottom: "1px solid rgba(72, 255, 161, 0.22)",
          background: "rgba(6, 10, 7, 0.74)",
          backdropFilter: "blur(12px)",
          position: "sticky",
          top: 0,
          zIndex: 10,
        }}>
          <div style={{
            maxWidth: 900,
            margin: "0 auto",
            padding: "14px 16px",
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
          }}>
            <Link href="/" style={{
              color: "#48ffa1",
              textDecoration: "none",
              fontSize: 14,
              fontWeight: 700,
            }}>← LUCKHACK</Link>
          </div>
        </header>

        <main style={{
          maxWidth: 900,
          margin: "0 auto",
          padding: "32px 16px",
        }}>
          <div style={{
            border: "1px solid rgba(72, 255, 161, 0.22)",
            background: "rgba(17, 33, 24, 0.55)",
            boxShadow: "0 20px 60px rgba(0, 0, 0, 0.6)",
            padding: 28,
          }}>
            <h1 style={{ fontSize: 20, fontWeight: 900, margin: "0 0 4px" }}>
              Allgemeine Geschäftsbedingungen (AGB)
            </h1>
            <p style={{ color: "rgba(208, 255, 227, 0.48)", fontSize: 12, margin: "0 0 28px" }}>
              LuckHack Stipendium Challenge · Stand: Februar 2026
            </p>

            <Section n="1" title="Geltungsbereich">
              <p>
                Diese AGB regeln die Teilnahme an der LuckHack Stipendium Challenge
                (nachfolgend «Challenge»). Veranstalterin ist eine private Initiative
                mit Sitz in der Schweiz. Mit der Teilnahme akzeptieren die
                Teilnehmenden diese Bedingungen.
              </p>
            </Section>

            <Section n="2" title="Teilnahmebedingungen">
              <ul>
                <li>Immatrikulation an einer Schweizer Universität oder Fachhochschule (Nachweis via Uni E-Mail Adresse)</li>
                <li>Einzelteilnahme, keine Teams</li>
                <li>Keine Altersbeschränkung</li>
                <li>Pro Person ist nur ein Account erlaubt</li>
              </ul>
            </Section>

            <Section n="3" title="Stipendium und Auszahlung">
              <ul>
                <li>Das Stipendium wird pro Semester vergeben</li>
                <li>Es deckt Studiengebühren, Prüfungsgebühren und Lehrmittel</li>
                <li>Auszahlung erfolgt direkt an die Hochschule oder als Erstattung mit Quittungen</li>
                <li>Es besteht kein Rechtsanspruch auf das Stipendium</li>
                <li>Höhe und Umfang können je Runde variieren</li>
              </ul>
            </Section>

            <Section n="4" title="Ablauf und Bewertung">
              <ul>
                <li>Teilnehmende verbinden sich per SSH mit dem Challenge Server</li>
                <li>Aufgaben werden automatisch bewertet</li>
                <li>Der höchste Score am Ende der Runde gewinnt</li>
                <li>Bei Gleichstand entscheidet der Zeitpunkt der Abgabe (früher = besser)</li>
              </ul>
            </Section>

            <Section n="5" title="Disqualifikation">
              <p>Die Veranstalterin behält sich vor, Teilnehmende bei folgenden Verstössen zu disqualifizieren:</p>
              <ul>
                <li>Manipulation des Systems oder der Bewertung</li>
                <li>Mehrfachteilnahme (mehrere Accounts)</li>
                <li>Falsche Angaben zur Identität oder Immatrikulation</li>
                <li>Verstösse gegen diese AGB</li>
              </ul>
            </Section>

            <Section n="6" title="Datenschutz">
              <ul>
                <li>Gespeichert werden ausschliesslich E-Mail Adresse und SSH Username</li>
                <li>Es werden keine Cookies gesetzt</li>
                <li>Daten werden nicht an Dritte weitergegeben</li>
                <li>Löschung der Daten auf Anfrage jederzeit möglich</li>
                <li>Speicherung erfolgt in der Schweiz</li>
              </ul>
            </Section>

            <Section n="7" title="Haftungsausschluss">
              <ul>
                <li>Keine Garantie für Verfügbarkeit des Challenge Servers</li>
                <li>Änderungen an Ablauf, Zeitplan und Regeln bleiben vorbehalten</li>
                <li>Kein Rechtsanspruch auf Durchführung der Challenge</li>
              </ul>
            </Section>

            <Section n="8" title="Gerichtsstand und anwendbares Recht">
              <p>
                Es gilt Schweizer Recht. Gerichtsstand ist Zürich.
              </p>
            </Section>

            <Section n="9" title="Kontakt" last>
              <p>
                Fragen zur Challenge oder zu diesen AGB: <a href="mailto:hello@luckhack.ch" style={{ color: "#48ffa1" }}>hello@luckhack.ch</a>
              </p>
            </Section>
          </div>
        </main>

        <footer style={{
          borderTop: "1px solid rgba(72, 255, 161, 0.22)",
          background: "rgba(6, 10, 7, 0.78)",
          backdropFilter: "blur(12px)",
        }}>
          <div style={{
            maxWidth: 900,
            margin: "0 auto",
            padding: "10px 16px",
            textAlign: "center" as const,
            color: "rgba(208, 255, 227, 0.66)",
            fontSize: 12,
          }}>
            2026 LuckHack &bull; <Link href="/" style={{ color: "inherit" }}>luckhack.ch</Link>
          </div>
        </footer>
      </div>
    </>
  );
}

function Section({ n, title, children, last }: { n: string; title: string; children: React.ReactNode; last?: boolean }) {
  return (
    <section style={{ marginBottom: last ? 0 : 24 }}>
      <h2 style={{
        fontSize: 14,
        fontWeight: 700,
        color: "#48ffa1",
        margin: "0 0 8px",
      }}>
        {n}. {title}
      </h2>
      <div style={{
        color: "rgba(208, 255, 227, 0.66)",
        fontSize: 12,
        lineHeight: 1.6,
      }}>
        {children}
      </div>
    </section>
  );
}
