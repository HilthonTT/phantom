/** The mark: a "p" whose counter is a small ghost, with the same notched hem as its stem. */
export function LogoMark({ className = "size-7" }: { className?: string }) {
  return (
    <svg viewBox="0 0 32 32" className={className} aria-hidden>
      <path
        fill="#f0193d"
        fillRule="evenodd"
        d="M16 3A11 11 0 0 0 5 14v15l3.75-3.2L12.5 29v-4.57A11 11 0 1 0 16 3Zm0 5.6a5 5 0 0 1 5 5v5.6l-2.5-2.1-2.5 2.1-2.5-2.1-2.5 2.1v-5.6a5 5 0 0 1 5-5Z"
      />
    </svg>
  );
}

export function Logo() {
  return (
    <span className="flex items-center gap-2">
      <LogoMark />
      <span className="text-[1.05rem] font-semibold tracking-tight text-white">phantom</span>
    </span>
  );
}
