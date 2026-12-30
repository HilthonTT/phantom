import Link from "next/link";
import { ArrowRight } from "lucide-react";

import { CopyCommand } from "@/components/copy-command";
import { Media } from "@/components/media";
import { ScreenGallery } from "@/components/screen-gallery";
import { SiteFooter } from "@/components/site-footer";
import { SiteHeader } from "@/components/site-header";
import { site } from "@/lib/site";

function Section({ title, intro, children }: { title: string; intro: string; children: React.ReactNode }) {
  return (
    <section className="border-t border-line">
      <div className="mx-auto max-w-6xl px-5 py-20">
        <h2 className="max-w-2xl text-3xl font-semibold tracking-tight text-white">{title}</h2>
        <p className="mt-4 max-w-2xl text-lg leading-relaxed text-mist-300">{intro}</p>
        <div className="mt-10">{children}</div>
      </div>
    </section>
  );
}

function Feature({
  title,
  text,
  media,
  alt,
  href,
  link,
}: {
  title: string;
  text: string;
  media: string;
  alt: string;
  href: string;
  link: string;
}) {
  return (
    <div className="grid items-center gap-x-12 gap-y-2 border-t border-line py-10 first:border-t-0 first:pt-0 last:pb-0 lg:grid-cols-[20rem_1fr]">
      <div>
        <h3 className="text-xl font-semibold text-white">{title}</h3>
        <p className="mt-3 leading-relaxed text-mist-300">{text}</p>
        <Link
          href={href}
          className="mt-4 inline-flex items-center gap-1.5 text-sm font-medium text-white underline decoration-signal underline-offset-4"
        >
          {link}
        </Link>
      </div>
      <Media src={media} alt={alt} />
    </div>
  );
}

const facts = [
  ["Destructive actions ask first", "Deleting a room or erasing an account asks you to type its name."],
  ["You cannot lock yourself out", "The server refuses to demote you, or to delete the admin room."],
  ["Every change is recorded", "The audit log keeps who did what, to what, and whether it worked."],
  ["Secrets stay on the server", "Settings are masked, and appservice tokens are never sent."],
];

export default function Home() {
  return (
    <>
      <SiteHeader />
      <main id="content">
        <section className="mx-auto max-w-6xl px-5 pt-16 sm:pt-24">
          <h1 className="max-w-3xl text-4xl font-semibold tracking-tight text-white sm:text-6xl sm:leading-[1.05]">
            A Matrix homeserver you run from the terminal
          </h1>
          <p className="mt-6 max-w-2xl text-lg leading-relaxed text-mist-300">
            phantom is a homeserver written in Rust and an admin console written in Go. Chat, manage accounts and
            rooms, follow the log and handle abuse reports without leaving the keyboard.
          </p>
          <div className="mt-8 flex flex-wrap items-center gap-x-6 gap-y-4">
            <Link
              href="/docs/quick-start/"
              className="inline-flex items-center gap-2 rounded-lg bg-white px-4 py-2.5 text-sm font-semibold text-ink-900 transition hover:bg-mist-200"
            >
              Get started <ArrowRight className="size-4" />
            </Link>
            <Link href="/docs/" className="text-sm font-medium text-white hover:underline">
              Read the docs
            </Link>
          </div>
          <p className="mt-8 max-w-2xl border-l-2 border-warning pl-4 text-sm leading-relaxed text-mist-300">
            phantom is early. It federates with other phantom servers, but has not been tried against Synapse or any
            other implementation.{" "}
            <Link href="/docs/status/" className="text-white underline decoration-line-strong underline-offset-4">
              See what works
            </Link>{" "}
            before you rely on it.
          </p>
          <div className="mt-6 pb-10">
            <Media
              src="overview.gif"
              alt="Signing in to the phantom console, then walking its sections"
              priority
            />
          </div>
        </section>

        <Section
          title="Run the server and talk on it, in one place"
          intro="Any account can sign in to the console and chat. An admin also sees the whole server, live, and can change it."
        >
          <Feature
            title="Chat"
            text="Your rooms with edits, reactions, typing and read receipts. Join a room with a command and start writing with enter."
            media="chat.gif"
            alt="Chatting in a room from the phantom console"
            href="/docs/chat/"
            link="How chat works"
          />
          <Feature
            title="Act on what you see"
            text="Press enter on a row to see what can be done to it, or type a command. Each action reports back what happened."
            media="actions.gif"
            alt="Making a user an admin and creating a registration token"
            href="/docs/actions/"
            link="All actions and commands"
          />
          <Feature
            title="Look inside a room"
            text="The room inspector shows a room's state, event graph and servers as the server holds them, for when federation goes wrong."
            media="inspect.gif"
            alt="Inspecting a room's state and timeline in the phantom console"
            href="/docs/inspecting/"
            link="Inspect rooms and logs"
          />
        </Section>

        <Section
          title="Every part of the server has a section"
          intro="The first account registered on a fresh server is its admin. Sign in with it and the sections fill from the server."
        >
          <ScreenGallery />
        </Section>

        <Section
          title="Careful with the things that matter"
          intro="The guard rails are in the server, so they hold for the console, the admin room and your own scripts alike."
        >
          <dl className="grid gap-x-12 gap-y-8 sm:grid-cols-2">
            {facts.map(([title, text]) => (
              <div key={title}>
                <dt className="font-semibold text-white">{title}</dt>
                <dd className="mt-1.5 leading-relaxed text-mist-300">{text}</dd>
              </div>
            ))}
          </dl>
        </Section>

        <Section
          title="Script it with the admin API"
          intro="The console is one client of a JSON API. Anything it shows or does, curl can do with an admin's access token."
        >
          <pre className="overflow-x-auto rounded-xl border border-line bg-ink-850 p-6 font-mono text-[0.85rem] leading-7 text-mist-200">
            <code>
              <span className="text-mist-400"># a registration token for ten people</span>
              {"\n"}curl -X POST localhost:8008/_phantom/admin/v1/registration_tokens \{"\n"}
              {"  "}-H <span className="text-success">&quot;Authorization: Bearer $TOKEN&quot;</span> \{"\n"}
              {"  "}-d <span className="text-success">&apos;{"{"}&quot;uses_allowed&quot;: 10{"}"}&apos;</span>
            </code>
          </pre>
          <Link
            href="/docs/admin-api/"
            className="mt-6 inline-flex items-center gap-1.5 text-sm font-medium text-white underline decoration-signal underline-offset-4"
          >
            Admin API reference
          </Link>
        </Section>

        <Section
          title="Build it from source"
          intro="One build gives you the server and the console. You need Rust, Go and a C++ compiler; the first build takes several minutes."
        >
          <div className="max-w-3xl">
            <CopyCommand command={site.install} />
          </div>
          <Link
            href="/docs/installation/"
            className="mt-6 inline-flex items-center gap-1.5 text-sm font-medium text-white underline decoration-signal underline-offset-4"
          >
            Installation guide
          </Link>
        </Section>
      </main>
      <SiteFooter />
    </>
  );
}
