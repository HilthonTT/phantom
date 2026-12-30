import type { MDXComponents } from "mdx/types";
import Link from "next/link";

import { CodeBlock } from "@/components/code-block";
import { DocsIndex } from "@/components/docs-nav";
import { Media } from "@/components/media";
import { Callout, Kbd } from "@/components/mdx-parts";

/** Markdown links within the site go through Link, which adds the deploy base path. */
function Anchor({ href = "", ...props }: React.ComponentProps<"a">) {
  if (href.startsWith("/")) {
    return <Link href={href} {...props} />;
  }

  return <a href={href} {...props} />;
}

/** A heading that links to itself, so a reader can point somebody at it. */
function heading(Tag: "h2" | "h3") {
  return function Heading({ id, children, ...props }: React.ComponentProps<"h2">) {
    return (
      <Tag id={id} className="group/heading" {...props}>
        {children}
        {id && (
          <a href={`#${id}`} aria-label="Link to this section" className="heading-link">
            #
          </a>
        )}
      </Tag>
    );
  };
}

/** Wide tables scroll by themselves instead of widening the page. */
function Table(props: React.ComponentProps<"table">) {
  return (
    <div className="table-scroll">
      <table {...props} />
    </div>
  );
}

export function useMDXComponents(components: MDXComponents): MDXComponents {
  return {
    ...components,
    a: Anchor,
    h2: heading("h2"),
    h3: heading("h3"),
    pre: CodeBlock,
    table: Table,
    Media,
    Callout,
    Kbd,
    DocsIndex,
  };
}
