import Link from "next/link";

import { site } from "@/lib/site";
import { GithubIcon } from "./github-icon";
import { Logo } from "./logo";
import { Search } from "./search";

const links = [
  { href: "/docs/", label: "Docs" },
  { href: "/docs/admin-api/", label: "Admin API" },
  { href: "/docs/status/", label: "Status" },
];

export function SiteHeader() {
  return (
    <header className="sticky top-0 z-40 border-b border-line bg-ink-900/90 backdrop-blur">
      <a
        href="#content"
        className="sr-only focus:not-sr-only focus:absolute focus:top-2 focus:left-2 focus:rounded focus:bg-white focus:px-3 focus:py-2 focus:text-ink-900"
      >
        Skip to content
      </a>
      <div className="mx-auto flex h-14 max-w-[88rem] items-center gap-6 px-5">
        <Link href="/" aria-label="phantom home">
          <Logo />
        </Link>
        <nav aria-label="Site" className="hidden items-center gap-5 text-sm text-mist-300 sm:flex">
          {links.map((l) => (
            <Link key={l.href} href={l.href} className="transition hover:text-white">
              {l.label}
            </Link>
          ))}
        </nav>
        <div className="ml-auto flex items-center gap-4">
          <Search />
          <a href={site.repo} aria-label="phantom on GitHub" className="text-mist-300 transition hover:text-white">
            <GithubIcon />
          </a>
        </div>
      </div>
    </header>
  );
}
