import { asset } from "@/lib/site";

type MediaProps = {
  src: string;
  alt: string;
  caption?: string;
  className?: string;
  priority?: boolean;
};

/** A screenshot or GIF of the phantom console, recorded with `make media`. */
export function Media({ src, alt, caption, className = "", priority }: MediaProps) {
  const img = (
    // eslint-disable-next-line @next/next/no-img-element
    <img
      src={asset(src.startsWith("/") ? src : `/media/${src}`)}
      alt={alt}
      loading={priority ? "eager" : "lazy"}
      className={`w-full rounded-xl border border-line-strong ${className}`}
    />
  );
  return (
    <figure className="not-prose my-8">
      {img}
      {caption && <figcaption className="mt-3 text-sm text-mist-400">{caption}</figcaption>}
    </figure>
  );
}
