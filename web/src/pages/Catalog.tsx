import { useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { CatalogRow, fetchCatalog } from "../api";

const any = "";

export default function Catalog() {
  const [rows, setRows] = useState<CatalogRow[] | null>(null);
  const [error, setError] = useState("");
  const [difficulty, setDifficulty] = useState(any);
  const [tag, setTag] = useState(any);
  const [lang, setLang] = useState(any);
  const [status, setStatus] = useState(any);

  useEffect(() => {
    fetchCatalog().then(setRows, (e) => setError(String(e)));
  }, []);

  const tags = useMemo(() => [...new Set(rows?.flatMap((r) => r.tags))].sort(), [rows]);
  const langs = useMemo(() => [...new Set(rows?.flatMap((r) => r.languages))].sort(), [rows]);

  const langOf = (r: CatalogRow) => lang || r.languages[0];
  const shown = (rows ?? []).filter(
    (r) =>
      (lang === any || r.languages.includes(lang)) &&
      (difficulty === any || r.difficulty === difficulty) &&
      (tag === any || r.tags.includes(tag)) &&
      (status === any || r.progress[langOf(r)]?.status === status),
  );

  if (error) return <main className="page"><p className="error">{error}</p></main>;
  if (!rows) return <main className="page">Loading…</main>;

  return (
    <main className="page">
      <h1>Exercises</h1>
      <div className="filters">
        <select value={lang} onChange={(e) => setLang(e.target.value)}>
          <option value={any}>any language</option>
          {langs.map((l) => <option key={l}>{l}</option>)}
        </select>
        <select value={difficulty} onChange={(e) => setDifficulty(e.target.value)}>
          <option value={any}>any difficulty</option>
          <option>easy</option><option>medium</option><option>hard</option>
        </select>
        <select value={tag} onChange={(e) => setTag(e.target.value)}>
          <option value={any}>any tag</option>
          {tags.map((t) => <option key={t}>{t}</option>)}
        </select>
        <select value={status} onChange={(e) => setStatus(e.target.value)}>
          <option value={any}>any status</option>
          <option>new</option><option>in progress</option><option>solved</option>
        </select>
      </div>
      <table className="catalog">
        <thead>
          <tr><th>Title</th><th>Difficulty</th><th>Tags</th><th>Levels</th><th>Languages</th><th>Status</th><th>Best</th><th>Source</th></tr>
        </thead>
        <tbody>
          {shown.map((r) => {
            const p = r.progress[langOf(r)];
            return (
              <tr key={r.slug}>
                <td><Link to={`/e/${r.slug}?lang=${langOf(r)}`}>{r.title}</Link></td>
                <td className={`difficulty ${r.difficulty}`}>{r.difficulty}</td>
                <td>{r.tags.join(", ")}</td>
                <td>{r.levels}</td>
                <td>{r.languages.join(", ")}</td>
                <td className={`status ${p?.status.replace(" ", "-")}`}>{p?.status}</td>
                <td>{p?.best_minutes != null ? `${p.best_minutes} min` : ""}</td>
                <td>{r.source && <a href={r.source} target="_blank" rel="noreferrer">link</a>}</td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </main>
  );
}
