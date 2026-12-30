import { searchIndex } from "@/lib/search";

export const dynamic = "force-static";

/** The docs search index, fetched when the search box first opens. */
export function GET() {
  return Response.json(searchIndex());
}
