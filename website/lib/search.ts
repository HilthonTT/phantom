import { readFileSync } from "node:fs";
import { join } from "node:path";
import GithubSlugger from "github-slugger";

import { allDocs } from "./docs";

/** One heading of the docs and the text beneath it. */
export type SearchEntry = { page: string; heading: string; href: string; text: string };

/** Reads the MDX pages into a search index, one entry per heading. */
export function searchIndex(): SearchEntry[] {
  return allDocs.flatMap(({ title, href }) => {
    const source = readFileSync(join(process.cwd(), "app", href, "page.mdx"), "utf8");
    // Headings get their ids from rehype-slug, which slugs the same way.
    const slugger = new GithubSlugger();
    const entries: SearchEntry[] = [];

    let fenced = false;
    for (const line of source.split("\n")) {
      if (line.startsWith("```")) {
        fenced = !fenced;
        continue;
      }

      const heading = fenced ? null : /^(#{1,3}) (.+)$/.exec(line);
      if (heading) {
        const text = plain(heading[2]);
        const slug = slugger.slug(text);
        const top = heading[1].length === 1;
        entries.push({ page: title, heading: top ? "" : text, href: top ? href : `${href}#${slug}`, text: "" });
        continue;
      }

      const last = entries.at(-1);
      if (last && !line.startsWith("export ")) last.text += ` ${plain(line)}`;
    }

    return entries.map((e) => ({ ...e, text: e.text.replace(/\s+/g, " ").trim() }));
  });
}

/** Drops Markdown and JSX syntax, keeping the words. */
function plain(line: string): string {
  return line
    .replace(/<\/?[A-Z][^>]*>/g, " ")
    .replace(/\[([^\]]+)\]\([^)]*\)/g, "$1")
    .replace(/^\s*\|?[\s:|-]+$/, "")
    .replace(/\\\|/g, "/")
    .replace(/[`*|]/g, " ")
    .trim();
}
