"use client";

import { useState } from "react";

import { asset } from "@/lib/site";

const screens = [
  { id: "overview", label: "Overview", note: "The server at a glance: version, uptime, sizes, the last backup." },
  { id: "users", label: "Users", note: "Every local account, who is an admin, and when each was last seen." },
  { id: "rooms", label: "Rooms", note: "Every room the server knows, with members, version and visibility." },
  { id: "federation", label: "Federation", note: "The servers you share rooms with, and how reaching each one goes." },
  { id: "media", label: "Media", note: "The media store by size, type and uploader." },
  { id: "services", label: "Services", note: "Every service in the server, its worker and its last error." },
  { id: "reports", label: "Reports", note: "Abuse reports from your users, to act on or dismiss." },
  { id: "logs", label: "Logs", note: "The server's recent log, filtered by level, module or text." },
  { id: "audit", label: "Audit", note: "Who changed what, from the API, the console or the admin room." },
];

/** A screenshot of each console section, picked from a row of tabs. */
export function ScreenGallery() {
  const [active, setActive] = useState(screens[0]);
  return (
    <div>
      <div className="flex gap-1 overflow-x-auto border-b border-line [scrollbar-width:none]">
        {screens.map((s) => (
          <button
            key={s.id}
            type="button"
            aria-pressed={active.id === s.id}
            onClick={() => setActive(s)}
            className={`-mb-px shrink-0 border-b-2 px-3 py-2.5 text-sm transition ${
              active.id === s.id
                ? "border-signal font-medium text-white"
                : "border-transparent text-mist-400 hover:text-white"
            }`}
          >
            {s.label}
          </button>
        ))}
      </div>
      <p className="my-5 text-mist-300">{active.note}</p>
      {/* eslint-disable-next-line @next/next/no-img-element */}
      <img
        src={asset(`/media/${active.id}.png`)}
        alt={`The phantom console's ${active.label} section`}
        className="w-full rounded-xl border border-line-strong"
      />
    </div>
  );
}
