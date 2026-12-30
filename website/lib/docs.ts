export type DocLink = { title: string; href: string; about: string };
export type DocSection = { title: string; links: DocLink[] };

/** Order of the docs sidebar and the previous/next links. */
export const docs: DocSection[] = [
  {
    title: "Getting started",
    links: [
      { title: "Introduction", href: "/docs/", about: "What phantom is, and who it is for" },
      { title: "Installation", href: "/docs/installation/", about: "Build the server and the console from source" },
      { title: "Quick start", href: "/docs/quick-start/", about: "From a build to a signed-in admin" },
      { title: "Status & limits", href: "/docs/status/", about: "What works, and what does not yet" },
    ],
  },
  {
    title: "The console",
    links: [
      { title: "Signing in", href: "/docs/signing-in/", about: "Servers, sessions and admin rights" },
      { title: "Finding your way", href: "/docs/navigation/", about: "Panels, tabs, filters and marks" },
      { title: "Chat", href: "/docs/chat/", about: "Read and write in your rooms" },
      { title: "Server sections", href: "/docs/sections/", about: "What each section shows" },
      { title: "Actions & commands", href: "/docs/actions/", about: "Change things from a row or the prompt" },
      { title: "Logs, audit & rooms", href: "/docs/inspecting/", about: "Follow the log and look inside a room" },
      { title: "Key bindings", href: "/docs/keybindings/", about: "Every key, by where it works" },
    ],
  },
  {
    title: "Running a server",
    links: [
      { title: "Configuration", href: "/docs/configuration/", about: "Where settings come from, and the main ones" },
      { title: "Deployment", href: "/docs/deployment/", about: "TLS, delegation, backups and metrics" },
      { title: "Moderation", href: "/docs/moderation/", about: "Block servers, quarantine media, purge history" },
      { title: "Admin commands", href: "/docs/admin-commands/", about: "Run the server from the admin room" },
      { title: "Admin API", href: "/docs/admin-api/", about: "Every route, for scripts" },
      { title: "Troubleshooting", href: "/docs/troubleshooting/", about: "Common problems and their causes" },
    ],
  },
  {
    title: "Contributing",
    links: [
      { title: "Architecture", href: "/docs/architecture/", about: "How the server and console are put together" },
      { title: "Development", href: "/docs/development/", about: "Checks, CI and conventions" },
      { title: "Recording media", href: "/docs/media/", about: "How this site's recordings are made" },
    ],
  },
];

export const allDocs: DocLink[] = docs.flatMap((s) => s.links);

/** The sidebar section a page is listed under. */
export function sectionOf(href: string): string | undefined {
  return docs.find((s) => s.links.some((l) => l.href === href))?.title;
}
