// A mentioned pull request, issue, comment or commit as a link (#267). A real `<a>` to the GitHub page (new tab,
// `noopener noreferrer`, the full URL as its title) whose plain click goes through the app: it asks to open the URL,
// which runs the `link.open` action → `OpenLinkCommand` (ADR-0033). shared never imports core, so the app provides
// what "open" means (`LinkOpenProvider`, core/adapters/navigation.adapter.tsx).
import { createContext, type ReactNode, use } from "react";
import type { Reference } from "../lib/references";

const LinkOpenContext = createContext<((url: string) => void) | null>(null);

export function LinkOpenContextProvider({
	open,
	children,
}: {
	open: (url: string) => void;
	children: ReactNode;
}) {
	return <LinkOpenContext value={open}>{children}</LinkOpenContext>;
}

/** The link's text: the short form, with "(comment)" when it points at a comment. */
export function referenceText(reference: Reference, commentOn: (label: string) => string): string {
	return reference.comment ? commentOn(reference.label) : reference.label;
}

export function ReferenceLink({
	reference,
	text,
	className,
}: {
	reference: Reference;
	/** What the link shows; defaults to the short form. */
	text?: string;
	className?: string;
}) {
	const open = use(LinkOpenContext);
	return (
		<a
			href={reference.url}
			title={reference.url}
			target="_blank"
			rel="noopener noreferrer"
			data-reference={reference.key}
			className={className}
			onClick={(event) => {
				// Modified clicks stay the browser's (it opens a tab anyway).
				if (
					!open ||
					event.defaultPrevented ||
					event.button !== 0 ||
					event.metaKey ||
					event.ctrlKey ||
					event.shiftKey ||
					event.altKey
				) {
					return;
				}
				event.preventDefault();
				open(reference.url);
			}}
		>
			{text ?? reference.label}
		</a>
	);
}
