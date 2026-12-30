"use client";

import { useRouter } from "next/navigation";
import { useEffect, useMemo, useRef, useState } from "react";
import { Search as SearchIcon } from "lucide-react";

import type { SearchEntry } from "@/lib/search";
import { asset } from "@/lib/site";

const LIMIT = 8;

/** Ranks an entry for the words typed: titles over headings over text; 0 is no match. */
function score(entry: SearchEntry, words: string[]): number {
  const page = entry.page.toLowerCase();
  const heading = entry.heading.toLowerCase();
  const text = entry.text.toLowerCase();

  let total = 0;
  for (const word of words) {
    const found =
      (page.includes(word) ? (entry.heading ? 3 : 10) : 0) +
      (heading.includes(word) ? 6 : 0) +
      (text.includes(word) ? 1 : 0);
    if (found === 0) return 0;
    total += found;
  }

  return total;
}

/** The part of the text around the first word found. */
function excerpt(text: string, words: string[]): string {
  const at = Math.max(0, ...words.map((w) => text.toLowerCase().indexOf(w)));
  const start = Math.max(0, at - 40);

  return `${start > 0 ? "…" : ""}${text.slice(start, start + 130)}${text.length > start + 130 ? "…" : ""}`;
}

/** The search button and its dialog, opened with / or ctrl+K. */
export function Search() {
  const router = useRouter();
  const dialog = useRef<HTMLDialogElement>(null);
  const input = useRef<HTMLInputElement>(null);
  const [index, setIndex] = useState<SearchEntry[] | null>(null);
  const [failed, setFailed] = useState(false);
  const [query, setQuery] = useState("");
  const [cursor, setCursor] = useState(0);

  const open = () => {
    if (dialog.current?.open) return;
    dialog.current?.showModal();
    input.current?.select();
    if (index) return;
    setFailed(false);
    fetch(asset("/search.json"))
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error(r.statusText))))
      .then(setIndex)
      .catch(() => setFailed(true));
  };

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const typing = e.target instanceof HTMLElement && e.target.closest("input, textarea, [contenteditable]");
      const wanted = (e.key === "k" && (e.ctrlKey || e.metaKey)) || (e.key === "/" && !typing);
      if (!wanted) return;
      e.preventDefault();
      open();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  });

  const words = useMemo(() => query.toLowerCase().split(/\s+/).filter(Boolean), [query]);
  const results = useMemo(() => {
    if (!index || words.length === 0) return [];
    return index
      .map((entry) => ({ entry, rank: score(entry, words) }))
      .filter((r) => r.rank > 0)
      .sort((a, b) => b.rank - a.rank)
      .slice(0, LIMIT)
      .map((r) => r.entry);
  }, [index, words]);

  const go = (entry?: SearchEntry) => {
    if (!entry) return;
    dialog.current?.close();
    router.push(entry.href);
  };

  return (
    <>
      <button
        type="button"
        onClick={open}
        aria-label="Search the docs"
        className="flex items-center gap-2 rounded-lg border border-line bg-ink-850 px-2.5 py-1.5 text-sm text-mist-400 transition hover:border-line-strong hover:text-white md:w-52"
      >
        <SearchIcon className="size-4" />
        <span className="hidden md:inline">Search docs</span>
        <kbd className="ml-auto hidden rounded border border-line px-1.5 font-mono text-[0.7rem] md:inline">/</kbd>
      </button>

      <dialog
        ref={dialog}
        aria-label="Search the docs"
        onClick={(e) => e.target === dialog.current && dialog.current?.close()}
        className="mx-auto mt-[12vh] w-[min(40rem,calc(100vw-2rem))] overflow-hidden rounded-xl border border-line-strong bg-ink-850 p-0 text-mist-200 shadow-2xl backdrop:bg-black/70"
      >
        <div className="flex items-center gap-3 border-b border-line px-4">
          <SearchIcon className="size-4 shrink-0 text-mist-400" />
          <input
            ref={input}
            type="search"
            value={query}
            placeholder="Search the docs"
            aria-label="Search the docs"
            onChange={(e) => {
              setQuery(e.target.value);
              setCursor(0);
            }}
            onKeyDown={(e) => {
              if (e.key === "ArrowDown" || e.key === "ArrowUp") {
                e.preventDefault();
                const step = e.key === "ArrowDown" ? 1 : -1;
                setCursor((c) => Math.min(Math.max(c + step, 0), Math.max(results.length - 1, 0)));
              } else if (e.key === "Enter") {
                e.preventDefault();
                go(results[cursor]);
              }
            }}
            className="w-full bg-transparent py-3.5 text-white outline-none placeholder:text-mist-400"
          />
        </div>
        <ul className="max-h-[55vh] overflow-y-auto p-2 empty:hidden">
          {results.map((entry, i) => (
            <li key={entry.href}>
              <button
                type="button"
                onClick={() => go(entry)}
                onMouseMove={() => setCursor(i)}
                className={`block w-full rounded-lg px-3 py-2 text-left ${i === cursor ? "bg-white/[0.07]" : ""}`}
              >
                <span className="text-sm font-medium text-white">{entry.heading || entry.page}</span>
                {entry.heading && <span className="ml-2 text-xs text-mist-400">{entry.page}</span>}
                <span className="mt-0.5 block truncate text-xs text-mist-400">{excerpt(entry.text, words)}</span>
              </button>
            </li>
          ))}
        </ul>
        {(failed || (index && words.length > 0 && results.length === 0)) && (
          <p className="px-5 py-6 text-sm text-mist-400">
            {failed ? "The search index could not be loaded." : `Nothing matches “${query}”.`}
          </p>
        )}
      </dialog>
    </>
  );
}
