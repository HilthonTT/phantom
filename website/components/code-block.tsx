"use client";

import { useRef, useState } from "react";
import { Check, Copy } from "lucide-react";

/** A code block with a button that copies it. */
export function CodeBlock(props: React.ComponentProps<"pre">) {
  const pre = useRef<HTMLPreElement>(null);
  const [copied, setCopied] = useState(false);

  return (
    <div className="group/code relative">
      <pre {...props} ref={pre} />
      <button
        type="button"
        aria-label={copied ? "Copied" : "Copy code"}
        onClick={async () => {
          await navigator.clipboard.writeText(pre.current?.innerText.trimEnd() ?? "");
          setCopied(true);
          setTimeout(() => setCopied(false), 1500);
        }}
        className="absolute top-2.5 right-2.5 rounded-md border border-line bg-ink-850 p-1.5 text-mist-400 opacity-0 transition group-hover/code:opacity-100 hover:text-white focus-visible:opacity-100"
      >
        {copied ? <Check className="size-3.5 text-success" /> : <Copy className="size-3.5" />}
      </button>
    </div>
  );
}
