import { useEffect, useState } from "react";

function format(ms: number) {
  const s = Math.max(0, Math.floor(ms / 1000));
  const mm = String(Math.floor(s / 60)).padStart(2, "0");
  return `${mm}:${String(s % 60).padStart(2, "0")}`;
}

export default function Timer({ startedAt, stoppedAt }: { startedAt: string; stoppedAt?: string }) {
  const [now, setNow] = useState(Date.now());
  useEffect(() => {
    if (stoppedAt) return;
    const id = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(id);
  }, [stoppedAt]);
  const end = stoppedAt ? Date.parse(stoppedAt) : now;
  return <span className={`timer ${stoppedAt ? "done" : ""}`}>{format(end - Date.parse(startedAt))}</span>;
}
