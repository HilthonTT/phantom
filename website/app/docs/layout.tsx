import { DocsCrumb, DocsMenu, DocsPager, DocsSidebar } from "@/components/docs-nav";
import { DocsToc } from "@/components/docs-toc";
import { SiteFooter } from "@/components/site-footer";
import { SiteHeader } from "@/components/site-header";

export default function DocsLayout({ children }: { children: React.ReactNode }) {
  return (
    <>
      <SiteHeader />
      <div className="mx-auto grid max-w-[88rem] gap-12 px-5 lg:grid-cols-[14rem_minmax(0,1fr)] xl:grid-cols-[14rem_minmax(0,1fr)_13rem]">
        <aside className="hidden lg:block">
          <div className="quiet-scroll sticky top-14 max-h-[calc(100vh-3.5rem)] overflow-y-auto py-10 pr-2">
            <DocsSidebar />
          </div>
        </aside>
        <main id="content" className="mx-auto w-full min-w-0 max-w-3xl py-8 lg:py-10">
          <DocsMenu />
          <DocsCrumb />
          <article className="prose prose-invert max-w-none">{children}</article>
          <DocsPager />
        </main>
        <aside className="hidden xl:block">
          <div className="quiet-scroll sticky top-14 max-h-[calc(100vh-3.5rem)] overflow-y-auto py-10">
            <DocsToc />
          </div>
        </aside>
      </div>
      <SiteFooter />
    </>
  );
}
