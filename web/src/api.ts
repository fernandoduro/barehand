export type Summary = { status: "new" | "in progress" | "solved"; best_minutes: number | null };

export type CatalogRow = {
  slug: string;
  title: string;
  source: string;
  difficulty: "easy" | "medium" | "hard";
  tags: string[];
  levels: number;
  languages: string[];
  progress: Record<string, Summary>;
};

export type Step = { call: unknown[]; expect: unknown };
export type Case = { name: string; steps: Step[] };
export type Level = { level: number; cases: Case[] };
export type LevelPass = { level: number; passed_at: string; runs: number };

export type ExerciseDetail = {
  slug: string;
  title: string;
  source: string;
  difficulty: string;
  tags: string[];
  levels: number;
  mode: "cases" | "native";
  languages: string[];
  lang: string;
  code: string;
  attempt: { id: number; started_at: string };
  passed_levels: LevelPass[];
  unlocked: number;
  statements: string[];
  cases: Level[];
};

export type CaseResult = {
  name: string;
  passed: boolean;
  step: number;
  call?: string;
  expect?: string;
  got?: string;
  error?: string;
};
export type LevelResult = { level: number; passed: boolean; cases: CaseResult[] };
export type Result = {
  status: "passed" | "failed" | "compile_error" | "timeout";
  output: string;
  duration_ms: number;
  levels: LevelResult[];
};
export type RunResponse = { result: Result; passed_levels: LevelPass[]; unlocked: number };

async function request<T>(method: string, url: string, body?: unknown, keepalive = false): Promise<T> {
  const resp = await fetch(url, {
    method,
    keepalive,
    headers: body === undefined ? undefined : { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!resp.ok) {
    const err = await resp.json().catch(() => ({ error: resp.statusText }));
    throw new Error(err.error ?? resp.statusText);
  }
  return resp.status === 204 ? (undefined as T) : resp.json();
}

const base = (slug: string) => `/api/exercises/${encodeURIComponent(slug)}`;

export const fetchCatalog = () => request<CatalogRow[]>("GET", "/api/exercises");
export const fetchExercise = (slug: string, lang: string) =>
  request<ExerciseDetail>("GET", `${base(slug)}?lang=${encodeURIComponent(lang)}`);
export const saveCode = (slug: string, lang: string, code: string, keepalive: boolean) =>
  request<void>("PUT", `${base(slug)}/code?lang=${encodeURIComponent(lang)}`, { code }, keepalive);
export const runCode = (slug: string, lang: string, code: string, level: number) =>
  request<RunResponse>("POST", `${base(slug)}/run`, { lang, code, level });
export const newAttempt = (slug: string, lang: string) =>
  request<ExerciseDetail>("POST", `${base(slug)}/attempts`, { lang });
