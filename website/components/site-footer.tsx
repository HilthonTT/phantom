import Link from "next/link";

import { site } from "@/lib/site";
import { Logo } from "./logo";

const columns = [
  {
    title: "Use it",
    links: [
      { href: "/docs/installation/", label: "Installation" },
      { href: "/docs/quick-start/", label: "Quick start" },
      { href: "/docs/configuration/", label: "Configuration" },
    ],
  },
  {
    title: "Run it",
    links: [
      { href: "/docs/deployment/", label: "Deployment" },
      { href: "/docs/moderation/", label: "Moderation" },
      { href: "/docs/admin-api/", label: "Admin API" },
    ],
  },
  {
    title: "Project",
    links: [
      { href: site.repo, label: "GitHub" },
      { href: `${site.repo}/issues`, label: "Issues" },
      { href: "/docs/development/", label: "Contributing" },
    ],
  },
];

export function SiteFooter() {
  return (
    <footer className="mt-16 border-t border-line">
      <div className="mx-auto grid max-w-[88rem] gap-10 px-5 py-12 text-sm sm:grid-cols-[1fr_auto]">
        <div className="text-mist-400">
          <Logo />
          <p className="mt-3">A Matrix homeserver in Rust, with a terminal console in Go.</p>
          <p className="mt-1">Apache-2.0 licensed.</p>
        </div>
        <div className="grid grid-cols-2 gap-10 sm:grid-cols-3 sm:gap-16">
          {columns.map((c) => (
            <div key={c.title}>
              <p className="font-medium text-white">{c.title}</p>
              <ul className="mt-3 space-y-2">
                {c.links.map((l) => (
                  <li key={l.href}>
                    <Link href={l.href} className="text-mist-400 transition hover:text-white">
                      {l.label}
                    </Link>
                  </li>
                ))}
              </ul>
            </div>
          ))}
        </div>
      </div>
    </footer>
  );
}
