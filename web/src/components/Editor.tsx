import MonacoEditor, { loader, OnMount } from "@monaco-editor/react";
import * as monaco from "monaco-editor";
import editorWorker from "monaco-editor/editor/editor.worker?worker";
import { useRef } from "react";

self.MonacoEnvironment = { getWorker: () => new editorWorker() };
loader.config({ monaco });

const options: monaco.editor.IStandaloneEditorConstructionOptions = {
  minimap: { enabled: false },
  fontSize: 14,
  tabSize: 4,
  insertSpaces: false,
  quickSuggestions: false,
  suggestOnTriggerCharacters: false,
  wordBasedSuggestions: "off",
  parameterHints: { enabled: false },
  inlineSuggest: { enabled: false },
  acceptSuggestionOnEnter: "off",
  tabCompletion: "off",
  snippetSuggestions: "none",
  hover: { enabled: "off" },
  matchBrackets: "always",
  automaticLayout: true,
  scrollBeyondLastLine: false,
};

type Props = { initialCode: string; language: string; onChange: (code: string) => void; onRun: () => void };

// Feeding typed text back through `value` lets a late render revert newer keystrokes,
// so the text is only set on mount; give Editor a new key to replace it.
export default function Editor({ initialCode, language, onChange, onRun }: Props) {
  const runRef = useRef(onRun);
  runRef.current = onRun;
  const mount: OnMount = (editor) => {
    editor.addCommand(monaco.KeyMod.CtrlCmd | monaco.KeyCode.Enter, () => runRef.current());
  };
  return (
    <MonacoEditor
      theme="vs-dark"
      language={language}
      defaultValue={initialCode}
      options={options}
      onMount={mount}
      onChange={(v) => onChange(v ?? "")}
    />
  );
}
