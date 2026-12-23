import { useEffect, useRef, useState } from "react";
import ReactMarkdown from "react-markdown";
import { Link, useParams, useSearchParams } from "react-router-dom";
import { ExerciseDetail, fetchExercise, newAttempt, Result, runCode, saveCode } from "../api";
import Editor from "../components/Editor";
import ResultsPanel from "../components/ResultsPanel";
import Timer from "../components/Timer";

const autosaveDelay = 1000;

// Saves and resets go out one at a time, so an older text cannot land after a newer one or
// after a reset, and reopening an exercise waits for those still open from the last visit.
let saves: Promise<void> = Promise.resolve();

export default function Exercise() {
  const { slug = "" } = useParams();
  const [params, setParams] = useSearchParams();
  const lang = params.get("lang");
  if (!lang) return <PickLanguage key={slug} slug={slug} onLang={(l) => setParams({ lang: l }, { replace: true })} />;
  return <Workspace key={`${slug}/${lang}`} slug={slug} lang={lang} onLang={(l) => setParams({ lang: l })} />;
}

function PickLanguage({ slug, onLang }: { slug: string; onLang: (lang: string) => void }) {
  const [error, setError] = useState("");
  useEffect(() => {
    let ignore = false;
    fetchExercise(slug, "").then((d) => { if (!ignore) onLang(d.lang); }, (e) => { if (!ignore) setError(String(e)); });
    return () => { ignore = true; };
  }, [slug]);
  return <main className="page">{error ? <p className="error">{error}</p> : "Loading…"}</main>;
}

type Props = { slug: string; lang: string; onLang: (lang: string) => void };

function Workspace({ slug, lang, onLang }: Props) {
  const [data, setData] = useState<ExerciseDetail | null>(null);
  const [editor, setEditor] = useState(0);
  const [tab, setTab] = useState(1);
  const [result, setResult] = useState<Result | null>(null);
  const [running, setRunning] = useState(false);
  const [resetting, setResetting] = useState(false);
  const [error, setError] = useState("");
  const [saveError, setSaveError] = useState("");
  const draft = useRef({ editor: 0, text: "", saved: true });
  const saveTimer = useRef<number | undefined>(undefined);
  const resetSent = useRef(false);
  const busy = running || resetting;

  const markSaved = (d: typeof draft.current) => {
    d.saved = true;
    if (draft.current === d) setSaveError("");
  };

  const send = async (keepalive = false) => {
    const d = draft.current;
    if (d.saved || resetSent.current) return;
    try {
      await saveCode(slug, lang, d.text, keepalive);
      markSaved(d);
    } catch (e) {
      if (draft.current === d && !d.saved) setSaveError(`Code not saved: ${e}`);
    }
  };

  const save = () => (saves = saves.then(() => send()));

  useEffect(() => {
    let ignore = false;
    saves.then(() => fetchExercise(slug, lang)).then((d) => {
      if (ignore) return;
      draft.current = { editor, text: d.code, saved: true };
      setData(d);
      setTab(d.unlocked);
    }, (e) => { if (!ignore) setError(String(e)); });
    const onPageHide = () => send(true);
    window.addEventListener("pagehide", onPageHide);
    return () => {
      ignore = true;
      window.clearTimeout(saveTimer.current);
      // While this save waits behind a slow one, a reload would discard it.
      save().then(() => window.removeEventListener("pagehide", onPageHide));
    };
  }, [slug, lang]);

  const onChange = (from: number, next: string) => {
    // After a reset the old editor stays on screen, and editable, until the next render.
    if (from !== draft.current.editor) return;
    draft.current = { editor: from, text: next, saved: false };
    window.clearTimeout(saveTimer.current);
    saveTimer.current = window.setTimeout(save, autosaveDelay);
  };

  const run = async () => {
    if (!data || busy) return;
    const d = draft.current;
    setRunning(true);
    setResult(null);
    setError("");
    try {
      const r = await runCode(slug, lang, d.text, data.unlocked);
      markSaved(d);
      setResult(r.result);
      if (r.unlocked !== data.unlocked || r.passed_levels.length !== data.passed_levels.length) {
        const next = await fetchExercise(slug, lang);
        setData(next);
        setTab(next.unlocked);
      }
    } catch (e) {
      setError(String(e));
    } finally {
      setRunning(false);
    }
  };

  const reset = () => {
    if (!window.confirm("Start a new attempt? The timer and levels restart and your code goes back to the starter.")) return;
    setResetting(true);
    setError("");
    saves = saves.then(async () => {
      await send();
      resetSent.current = true;
      try {
        const d = await newAttempt(slug, lang);
        draft.current = { editor: editor + 1, text: d.code, saved: true };
        setEditor(editor + 1);
        setSaveError("");
        setData(d);
        setTab(1);
        setResult(null);
      } catch (e) {
        setError(String(e));
      }
      resetSent.current = false;
      setResetting(false);
      await send();
    });
  };

  if (error && !data) return <main className="page"><p className="error">{error}</p></main>;
  if (!data) return <main className="page">Loading…</main>;

  const allPassed = data.passed_levels.find((p) => p.level === data.levels);

  return (
    <div className="exercise">
      <header className="bar">
        <Link to="/">← Exercises</Link>
        <strong>{data.title}</strong>
        {data.source && <a href={data.source} target="_blank" rel="noreferrer">source</a>}
        <span className="spacer" />
        {error && <span className="error">{error}</span>}
        {saveError && <span className="error">{saveError}</span>}
        <select value={lang} onChange={(e) => onLang(e.target.value)}>
          {data.languages.map((l) => <option key={l}>{l}</option>)}
        </select>
        <Timer startedAt={data.attempt.started_at} stoppedAt={allPassed?.passed_at} />
        <button onClick={reset} disabled={busy}>Reset</button>
        <button className="primary" onClick={run} disabled={busy}>Run (Ctrl+Enter)</button>
      </header>
      <section className="statement">
        <nav className="tabs">
          {Array.from({ length: data.levels }, (_, i) => i + 1).map((n) => (
            <button key={n} disabled={n > data.unlocked} className={n === tab ? "active" : ""} onClick={() => setTab(n)}>
              Level {n}{data.passed_levels.some((p) => p.level === n) ? " ✓" : ""}
            </button>
          ))}
        </nav>
        <ReactMarkdown>{data.statements[tab - 1] ?? ""}</ReactMarkdown>
      </section>
      <section className="editor">
        <Editor key={editor} initialCode={data.code} language={lang} onChange={(next) => onChange(editor, next)} onRun={run} />
      </section>
      <section className="bottom">
        <ResultsPanel result={result} running={running} />
      </section>
    </div>
  );
}
