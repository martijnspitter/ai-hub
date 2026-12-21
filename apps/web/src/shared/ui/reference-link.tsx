// A mentioned pull request, issue, comment or commit as a link (#267). A real `<a>` to the GitHub page (new tab,
// `noopener noreferrer`, the full URL as its title) whose plain click goes through the app: it asks to open the URL,
// which runs the `link.open` action → `OpenLinkCommand` (ADR-0033). shared never imports core, so the app provides
// what "open" means (`LinkOpenProvider`, core/adapters/navigation.adapter.tsx).
import { createContext, type ReactNode, use } from "react";
import { type Reference, sameCommit } from "../lib/references";
import { ReferenceTag, type ReferenceTagViewModel } from "./reference-tag";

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

/**
 * The pull requests and issues a thread's hub knows the state of, by `itemKey` (#636): each as its tag (#729). A commit
 * (#850) is there by `commitKey` (the repo and the sha the thread's hub holds: as written until it opened the diff, then
 * in full); it has no state, its tag shows its title once the hub has it.
 */
export type ReferenceStates = Readonly<
	Record<
		string,
		{
			/** The kind, the state in words and tone and, for a pull request, its CI (#646). */
			readonly tag: ReferenceTagViewModel;
			/** A Linear issue's page (#643): a key in a message links there. Only an http(s) URL. */
			readonly url?: string;
		}
	>
>;

const ReferenceStatesContext = createContext<ReferenceStates | null>(null);

/** What the links below it show as reference tags: the thread's pull requests and issues the hub knows the state of. */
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

/** The tag the thread's hub has for a reference. A commit written short finds the one the hub holds in full, and the reverse. */
function knownTag(
	states: ReferenceStates | null,
	reference: Reference,
): ReferenceStates[string] | undefined {
	if (!states || reference.comment) {
		return undefined;
	}
	const exact = states[reference.key];
	if (exact || reference.kind !== "commit") {
		return exact;
	}
	const at = reference.key.lastIndexOf("@");
	const repo = reference.key.slice(0, at + 1);
	const sha = reference.key.slice(at + 1);
	const found = Object.keys(states).find(
		(key) => key.startsWith(repo) && sameCommit(key.slice(repo.length), sha),
	);
	return found === undefined ? undefined : states[found];
}

/**
 * A reference in a message: its link inside one reference tag with its state and CI (#729) when the thread's hub knows
 * it, else the plain link. A comment is always the plain link. A commit (#850) is a tag with its title once the hub has
 * it. The tag shows its own short label (#754), whatever way the reference was written.
 */
export function ReferenceWithState({
	reference,
	text,
}: {
	reference: Reference;
	/** What the link shows; defaults to the short form. */
	text?: string | undefined;
}) {
	const known = knownTag(use(ReferenceStatesContext), reference);
	if (!known) {
		return (
			<ReferenceLink reference={reference} text={text} className="text-accent-strong underline" />
		);
	}
	return <LinkedReferenceTag tag={known.tag} reference={reference} />;
}

/** A reference tag whose label is the reference's link (#754): the provider's mark and the short label, opened through the app. */
export function LinkedReferenceTag({
	tag,
	reference,
}: {
	tag: ReferenceTagViewModel;
	reference: Reference;
}) {
	return (
		<ReferenceTag
			tag={tag}
			itemKey={reference.key}
			diffLink={reference.kind === "linear" ? undefined : reference.key}
		>
			{(label) => (
				<ReferenceLink reference={reference} className="hover:underline">
					{label}
				</ReferenceLink>
			)}
		</ReferenceTag>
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
	children,
}: {
	reference: Reference;
	/** What the link shows; defaults to the short form. */
	text?: string | undefined;
	className?: string;
	/** What the link shows instead of text: a reference tag's label (#754). */
	children?: ReactNode;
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
			{children ?? text ?? reference.label}
		</a>
	);
}
