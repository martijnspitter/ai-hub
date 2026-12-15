import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { referenceFromUrl } from "@/shared/lib/references";
import { ReferenceLink } from "@/shared/ui/reference-link";
import { ReferenceTag } from "@/shared/ui/reference-tag";
import type { ReferenceRowViewModel } from "../types/reference.types";
import { useReferenceActions } from "../use-cases/use-reference-actions.use-case";

// On a phone every control is at least 44px tall (docs/design/04 §10a).
const linkClass = "hover:underline max-md:inline-flex max-md:min-h-11 max-md:items-center";

/** A pull request or issue: through the app's link action when its URL says so, else a plain link. */
function ReferenceItemLink({ url, children }: { url: string; children: ReactNode }) {
	const reference = referenceFromUrl(url);
	if (reference) {
		return (
			<ReferenceLink reference={reference} className={linkClass}>
				{children}
			</ReferenceLink>
		);
	}
	return (
		<a href={url} target="_blank" rel="noreferrer noopener" className={linkClass}>
			{children}
		</a>
	);
}

/** "Unlink" on a Linear issue (#643): the thread stops following it. The hub decides who may. */
function UnlinkButton({ threadId, issue }: { threadId: string; issue: string }) {
	const { linearConnected, onUnlink } = useReferenceActions(threadId);
	if (!linearConnected) {
		return null;
	}
	return (
		<button
			type="button"
			aria-label={translate("overview.references.unlinkLabel", { item: issue })}
			title={translate("overview.references.unlink.hint", { item: issue })}
			onClick={() => onUnlink(issue)}
			className="ml-auto shrink-0 rounded-control px-2 py-0.5 text-ink-muted text-xs hover:bg-hover hover:text-ink focus-visible:outline-2 focus-visible:outline-focus max-md:min-h-11"
		>
			{translate("overview.references.unlink")}
		</button>
	);
}

/**
 * The Overview's "Pull requests and issues" (#364, #636): each as one reference tag with its state and CI (#729), its
 * kind and title, who opened it and who was asked to review, how it was linked, and "withheld: secret detected" where a
 * field held a secret. `note` is the quiet "No live events". A Linear issue shows its status in its tag, who it is assigned to and its priority,
 * and can be unlinked from `threadId` (#643).
 */
export function ReferencesBodyView({
	threadId,
	rows,
	empty,
	note,
}: {
	threadId: string;
	rows: readonly ReferenceRowViewModel[];
	empty: string | null;
	note: string | null;
}) {
	if (empty) {
		return <p className="text-ink-muted text-sm">{empty}</p>;
	}
	return (
		<>
			<ul className="flex flex-col gap-2">
				{rows.map((row) => (
					<li key={row.key} data-testid="reference-row" className="flex flex-col text-sm">
						<span className="flex flex-wrap items-center gap-x-2 gap-y-1">
							<ReferenceTag tag={row.tag} itemKey={row.itemKey}>
								{(label) => <ReferenceItemLink url={row.url}>{label}</ReferenceItemLink>}
							</ReferenceTag>
							{row.linearKey && <UnlinkButton threadId={threadId} issue={row.linearKey} />}
						</span>
						<span className="text-ink-muted text-xs">
							{row.tag.kindLabel}
							{row.title && ` · ${row.title}`}
						</span>
						{row.linearFacts && <span className="text-ink-muted text-xs">{row.linearFacts}</span>}
						{row.people && <span className="text-ink-muted text-xs">{row.people}</span>}
						{row.linkedBy && <span className="text-ink-muted text-xs">{row.linkedBy}</span>}
						{row.withheld && <span className="text-warning text-xs">{row.withheld}</span>}
					</li>
				))}
			</ul>
			{note && (
				<p
					className="mt-2 text-ink-muted text-xs"
					title={translate("overview.references.noLiveEvents.hint")}
				>
					{note}
				</p>
			)}
		</>
	);
}
