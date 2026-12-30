"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { ArrowLeft, ArrowRight, PencilLine } from "lucide-react";

import { allDocs, docs, sectionOf } from "@/lib/docs";
import { site } from "@/lib/site";

function useCurrent() {
  const path = usePathname();
  return path.endsWith("/") ? path : `${path}/`;
}

export function DocsSidebar() {
  const current = useCurrent();
  return (
    <nav aria-label="Documentation" className="space-y-7 text-sm">
      {docs.map((section) => (
        <div key={section.title}>
          <p className="mb-2 font-medium text-white">{section.title}</p>
          <ul className="border-l border-line">
            {section.links.map((link) => {
              const active = current === link.href;
              return (
                <li key={link.href}>
                  <Link
                    href={link.href}
                    aria-current={active ? "page" : undefined}
                    className={`-ml-px block border-l py-1.5 pl-4 transition ${
                      active
                        ? "border-signal font-medium text-white"
                        : "border-transparent text-mist-400 hover:border-line-strong hover:text-white"
                    }`}
                  >
                    {link.title}
                  </Link>
                </li>
              );
            })}
          </ul>
        </div>
      ))}
    </nav>
  );
}

/** The page menu on a narrow screen, closed again by following a link. */
export function DocsMenu() {
  const current = useCurrent();
  const page = allDocs.find((d) => d.href === current);
  return (
    <details key={current} className="mb-8 rounded-lg border border-line bg-ink-850 lg:hidden">
      <summary className="cursor-pointer px-4 py-3 text-sm text-mist-300">
        Menu <span className="text-mist-400">·</span> <span className="text-white">{page?.title}</span>
      </summary>
      <div className="border-t border-line p-4">
        <DocsSidebar />
      </div>
    </details>
  );
}

export function DocsCrumb() {
  const section = sectionOf(useCurrent());
  return section ? <p className="mb-3 text-sm font-medium text-signal-soft">{section}</p> : null;
}

export function DocsPager() {
  const current = useCurrent();
  const index = allDocs.findIndex((d) => d.href === current);
  const prev = index > 0 ? allDocs[index - 1] : undefined;
  const next = index >= 0 && index < allDocs.length - 1 ? allDocs[index + 1] : undefined;
  const card = "rounded-lg border border-line p-4 transition hover:border-line-strong hover:bg-ink-850";
  return (
    <div className="mt-16 border-t border-line pt-6">
      <a
        href={`${site.repo}/edit/main/website/app${current}page.mdx`}
        className="inline-flex items-center gap-2 text-sm text-mist-400 transition hover:text-white"
      >
        <PencilLine className="size-3.5" /> Edit this page
      </a>
      <div className="mt-6 grid gap-4 sm:grid-cols-2">
        {prev ? (
          <Link href={prev.href} className={card}>
            <span className="flex items-center gap-1.5 text-xs text-mist-400">
              <ArrowLeft className="size-3" /> Previous
            </span>
            <span className="mt-1 block font-medium text-white">{prev.title}</span>
          </Link>
        ) : (
          <span />
        )}
        {next && (
          <Link href={next.href} className={`${card} text-right`}>
            <span className="flex items-center justify-end gap-1.5 text-xs text-mist-400">
              Next <ArrowRight className="size-3" />
            </span>
            <span className="mt-1 block font-medium text-white">{next.title}</span>
          </Link>
        )}
      </div>
    </div>
  );
}

/** Every page with a line on what it covers, for the introduction. */
export function DocsIndex() {
  return (
    <div className="not-prose mt-6 space-y-8">
      {docs.map((section) => (
        <div key={section.title}>
          <p className="mb-3 text-sm font-medium text-white">{section.title}</p>
          <ul className="grid gap-px overflow-hidden rounded-lg border border-line bg-line sm:grid-cols-2">
            {section.links
              .filter((l) => l.href !== "/docs/")
              .map((l) => (
                <li key={l.href} className="bg-ink-900 last:odd:sm:col-span-2">
                  <Link href={l.href} className="block h-full px-4 py-3 transition hover:bg-ink-850">
                    <span className="text-sm font-medium text-white">{l.title}</span>
                    <span className="mt-0.5 block text-sm text-mist-400">{l.about}</span>
                  </Link>
                </li>
              ))}
          </ul>
        </div>
      ))}
    </div>
  );
}
