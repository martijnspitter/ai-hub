import { translate } from "@/core/i18n/translate";
import { referenceFromUrl } from "@/shared/lib/references";
import { Badge } from "@/shared/ui/badge";
import { ReferenceLink } from "@/shared/ui/reference-link";
import type { ReferenceRowViewModel } from "../types/reference.types";

// On a phone every control is at least 44px tall (docs/design/04 §10a).
const linkClass =
	"truncate text-accent-strong hover:underline max-md:inline-flex max-md:min-h-11 max-md:items-center";

/** A pull request or issue: through the app's link action when its URL says so, else a plain link. */
function ReferenceItemLink({ url, text }: { url: string; text: string }) {
	const reference = referenceFromUrl(url);
	if (reference) {
		return <ReferenceLink reference={reference} text={text} className={linkClass} />;
	}
	return (
		<a href={url} target="_blank" rel="noreferrer noopener" className={linkClass}>
			{text}
		</a>
	);
}

/**
 * The Overview's "Pull requests and issues" (#364, #636): each with its state pill, kind and title, who opened it and
 * who was asked to review, how it was linked, and "withheld: secret detected" where a field held a secret. `note` is
 * the quiet "No live events".
 */
export function ReferencesBodyView({
	rows,
	empty,
	note,
}: {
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
						<span className="flex items-center gap-2">
							<ReferenceItemLink url={row.url} text={row.label} />
							<Badge tone={row.state.tone}>{row.state.label}</Badge>
						</span>
						<span className="text-ink-muted text-xs">
							{row.kindLabel}
							{row.title && ` · ${row.title}`}
						</span>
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
