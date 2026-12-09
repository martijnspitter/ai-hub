// A mentioned pull request, issue, comment or commit as a link (#267). A real `<a>` to the GitHub page (new tab,
// `noopener noreferrer`, the full URL as its title) whose plain click goes through the app: it asks to open the URL,
// which runs the `link.open` action → `OpenLinkCommand` (ADR-0033). shared never imports core, so the app provides
// what "open" means (`LinkOpenProvider`, core/adapters/navigation.adapter.tsx).
import { createContext, type ReactNode, use } from "react";
import type { Reference } from "../lib/references";
import { Badge, type BadgeTone } from "./badge";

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

/** The state of the pull requests and issues a thread's hub knows, by `itemKey`, in words (#636). */
export type ReferenceStates = Readonly<
	Record<
		string,
		{
			readonly label: string;
			readonly tone: BadgeTone;
			/** A pull request's CI (#646): "CI failed · 2 of 5"; absent when the hub knows of no check. */
			readonly ci?: { readonly label: string; readonly tone: BadgeTone };
			/** A Linear issue's page (#643): a key in a message links there. Only an http(s) URL. */
			readonly url?: string;
		}
	>
>;

const ReferenceStatesContext = createContext<ReferenceStates | null>(null);

/** What the links below it show as state pills: the thread's pull requests and issues the hub knows the state of. */
export function ReferenceStatesProvider({
	states,
	children,
}: {
	states: ReferenceStates;
	children: ReactNode;
}) {
	return <ReferenceStatesContext value={states}>{children}</ReferenceStatesContext>;
}

/** The thread's known pull requests and issues, by `itemKey` (Linear issues by `linearItemKey`); empty outside a thread. */
export function useReferenceStates(): ReferenceStates {
	return use(ReferenceStatesContext) ?? {};
}

/** The state of the pull request or issue a link points at, as a small pill; nothing when it isn't known. */
export function ReferenceStatePill({ reference }: { reference: Reference }) {
	const states = use(ReferenceStatesContext);
	const state =
		reference.kind === "commit" || reference.comment ? undefined : states?.[reference.key];
	if (!state) {
		return null;
	}
	return (
		<>
			<Badge tone={state.tone} data-reference-state={reference.key} className="ml-1 align-baseline">
				{state.label}
			</Badge>
			{state.ci && (
				<Badge
					tone={state.ci.tone}
					data-reference-ci={reference.key}
					className="ml-1 align-baseline"
				>
					{state.ci.label}
				</Badge>
			)}
		</>
	);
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
				// Modified clicks stay the browser's (it opens a tab anyway), and so does a Linear issue: the app opens
				// GitHub pages only.
				if (
					!open ||
					reference.kind === "linear" ||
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
