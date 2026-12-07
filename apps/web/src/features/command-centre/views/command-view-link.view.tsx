import { useCommandViewLink } from "../use-cases/use-command-view-link.use-case";

/** Renders nothing: it opens the command centre in `view` with `query` typed. A route renders it over a page. */
export function CommandViewLinkView({ view, query }: { view: string; query: string }) {
	useCommandViewLink(view, query);
	return null;
}
