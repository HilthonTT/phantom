"use client";

import { useState } from "react";
import { Check, Copy } from "lucide-react";

export function CopyCommand({ command }: { command: string }) {
  const [copied, setCopied] = useState(false);
  return (
    <div className="flex w-full items-center gap-3 rounded-lg border border-line-strong bg-ink-850 py-1.5 pr-1.5 pl-4 font-mono text-[0.8rem]">
      <span className="select-none text-mist-400">$</span>
      <code className="flex-1 overflow-x-auto whitespace-nowrap text-left text-mist-100 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden">
        {command}
      </code>
      <button
        type="button"
        aria-label="Copy command"
        onClick={async () => {
          await navigator.clipboard.writeText(command);
          setCopied(true);
          setTimeout(() => setCopied(false), 1500);
        }}
        className="rounded-lg p-2 text-mist-400 transition hover:bg-white/5 hover:text-white"
      >
        {copied ? (
          <Check className="size-4 text-success" />
        ) : (
          <Copy className="size-4" />
        )}
      </button>
    </div>
  );
}
