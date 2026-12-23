import { Result } from "../api";

const labels: Record<Result["status"], string> = {
  passed: "All tests passed",
  failed: "Some tests failed",
  compile_error: "Compile error",
  timeout: "Timed out",
};

export default function ResultsPanel({ result, running }: { result: Result | null; running: boolean }) {
  if (running) return <div className="results">Running…</div>;
  if (!result) return <div className="results muted">Run the tests with Ctrl+Enter.</div>;
  return (
    <div className="results">
      <div className={`result-status ${result.status}`}>
        {labels[result.status]} <span className="muted">{result.duration_ms} ms</span>
      </div>
      {result.output && <pre className="output">{result.output}</pre>}
      {result.levels.map((l) => (
        <div key={l.level} className="level-result">
          <div className={l.passed ? "ok" : "bad"}>Level {l.level}: {l.passed ? "passed" : "failed"}</div>
          {l.cases.map((c) => (
            <div key={c.name} className={`case ${c.passed ? "ok" : "bad"}`}>
              <span>{c.passed ? "✓" : "✗"} {c.name}</span>
              {!c.passed && (
                <dl>
                  {c.call && (<><dt>call</dt><dd><code>{c.call}</code></dd></>)}
                  {c.expect && (<><dt>expected</dt><dd><code>{c.expect}</code></dd></>)}
                  {c.got && (<><dt>got</dt><dd><code>{c.got}</code></dd></>)}
                  {c.error && (<><dt>error</dt><dd><pre>{c.error}</pre></dd></>)}
                </dl>
              )}
            </div>
          ))}
        </div>
      ))}
    </div>
  );
}
