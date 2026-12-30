"use client";

import { usePathname } from "next/navigation";
import { useEffect, useState } from "react";

type Heading = { id: string; text: string; nested: boolean };

/** The page's headings, with the one being read marked. */
export function DocsToc() {
  const path = usePathname();
  const [headings, setHeadings] = useState<Heading[]>([]);
  const [active, setActive] = useState("");

  useEffect(() => {
    const found = [...document.querySelectorAll<HTMLElement>("article h2[id], article h3[id]")];
    setHeadings(
      found.map((h) => ({ id: h.id, text: h.innerText.replace(/\s*#$/, ""), nested: h.tagName === "H3" })),
    );

    // The heading being read is the last one above the upper part of the page.
    const update = () => {
      const above = found.filter((h) => h.getBoundingClientRect().top < 140);
      setActive((above.at(-1) ?? found[0])?.id ?? "");
    };
    update();
    window.addEventListener("scroll", update, { passive: true });
    return () => window.removeEventListener("scroll", update);
  }, [path]);

  if (headings.length < 2) return null;

  return (
    <nav aria-label="On this page" className="text-[0.8125rem]">
      <p className="mb-3 font-medium text-white">On this page</p>
      <ul className="border-l border-line">
        {headings.map((h) => (
          <li key={h.id}>
            <a
              href={`#${h.id}`}
              className={`-ml-px block border-l py-1 transition ${h.nested ? "pl-7" : "pl-4"} ${
                h.id === active
                  ? "border-signal text-white"
                  : "border-transparent text-mist-400 hover:text-white"
              }`}
            >
              {h.text}
            </a>
          </li>
        ))}
      </ul>
    </nav>
  );
}
