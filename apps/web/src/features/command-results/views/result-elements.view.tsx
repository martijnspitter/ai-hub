import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { Markdown } from "@/shared/ui/markdown";
import { LinkedReferenceTag } from "@/shared/ui/reference-link";
import { ScrollArea, scrollSurfaceClass } from "@/shared/ui/scroll-area";
import type {
	DiffRow,
	ResultDiff,
	ResultElement,
	ResultFinding,
	ResultListRow,
	ResultReference,
} from "../types/command-result.types";

export function ResultTag({ reference }: { reference: ResultReference }) {
	return <LinkedReferenceTag tag={reference.tag} reference={reference.reference} />;
}

function ListRows({ rows }: { rows: readonly ResultListRow[] }) {
	return (
		<ul className="flex flex-col gap-2">
			{rows.map((row) => (
				<li key={row.key} className="flex flex-col gap-1">
					<span className="text-ink text-sm leading-5">{row.text}</span>
					{(row.reference || row.note) && (
						<span className="flex flex-wrap items-center gap-2">
							{row.reference && <ResultTag reference={row.reference} />}
							{row.note && <span className="text-ink-muted text-xs">{row.note}</span>}
						</span>
					)}
				</li>
			))}
		</ul>
	);
}

/** What a reply to an element does: quote it (Markdown) in the thread's composer. Absent in the workshop. */
type OnReply = ((quote: string) => void) | undefined;

function ReplyButton({
	label,
	onReply,
	quote,
	className = "ml-auto",
}: {
	label: string;
	onReply: OnReply;
	quote: string;
	className?: string;
}) {
	if (!onReply) {
		return null;
	}
	return (
		<Button
			variant="ghost"
			aria-label={label}
			className={cx("px-1.5 py-0.5 font-sans text-xs", className)}
			onClick={() => onReply(quote)}
		>
			{translate("commandResult.action.reply")}
		</Button>
	);
}

/** A finding as a note: severity, where, what, and why. `compact` leaves out the location (it sits on its line). */
function FindingNote({
	finding,
	compact,
	onReply,
}: {
	finding: ResultFinding;
	compact?: boolean;
	onReply?: OnReply;
}) {
	return (
		<div
			data-finding={finding.severity}
			className={cx(
				"flex flex-col gap-1 rounded-control border-l-2 bg-surface-sunken px-3 py-2",
				finding.severity === "high" && "border-danger",
				finding.severity === "medium" && "border-warning",
				finding.severity === "low" && "border-line",
			)}
		>
			<div className="flex flex-wrap items-center gap-2">
				<Badge tone={finding.severityTone}>{finding.severityLabel}</Badge>
				<span className="font-medium text-ink text-sm">{finding.title}</span>
				{!compact && <code className="font-mono text-ink-muted text-xs">{finding.location}</code>}
				<ReplyButton
					label={translate("commandResult.reply.finding", { location: finding.location })}
					onReply={onReply}
					quote={finding.quote}
				/>
			</div>
			<Markdown body={finding.note} labels={markdownLabels()} className="text-ink-muted text-sm" />
			{finding.excerpt && !compact && <Markdown body={finding.excerpt} labels={markdownLabels()} />}
		</div>
	);
}

const rowTone: Record<DiffRow["kind"], string> = {
	hunk: "bg-accent-soft text-ink-muted",
	context: "",
	added: "bg-success-soft",
	removed: "bg-danger-soft",
};

const sign: Record<DiffRow["kind"], string> = { hunk: "", context: " ", added: "+", removed: "−" };

/** One file's hunks with line numbers, and each finding right under the line it is about. */
function DiffView({ diff, onReply }: { diff: ResultDiff; onReply?: OnReply }) {
	return (
		<figure
			aria-label={translate("commandResult.diff.label", { path: diff.path })}
			className={cx(
				"overflow-hidden rounded-control border border-line bg-surface-sunken",
				scrollSurfaceClass.sunken,
			)}
		>
			<figcaption className="flex items-center justify-between gap-2 border-line border-b px-3 py-1.5 text-xs">
				<code className="truncate font-mono text-ink">{diff.path}</code>
				<span className="shrink-0 font-mono text-ink-muted">{diff.counts}</span>
			</figcaption>
			<ScrollArea axis="x" viewportClassName="py-1 font-mono text-[0.8125rem] leading-5">
				<table className="w-max min-w-full border-collapse">
					<tbody>
						{diff.rows.map((row) => [
							<tr key={row.key} data-diff={row.kind} className={rowTone[row.kind]}>
								<td className="w-10 select-none px-2 text-right text-ink-muted">
									{row.oldLine ?? ""}
								</td>
								<td className="w-10 select-none px-2 text-right text-ink-muted">
									{row.newLine ?? ""}
								</td>
								<td className="select-none pl-1 text-ink-muted">{sign[row.kind]}</td>
								<td className="whitespace-pre pr-4 pl-1 text-code-foreground">
									{row.quote && onReply ? (
										<span className="flex items-center gap-3">
											<ReplyButton
												label={translate("commandResult.reply.hunk", { path: diff.path })}
												onReply={onReply}
												quote={row.quote}
												className="-ml-1"
											/>
											<span>{row.text}</span>
										</span>
									) : (
										row.text
									)}
								</td>
							</tr>,
							...row.findings.map((f) => (
								<tr
									key={`${row.key}-${f.key}`}
									aria-label={translate("commandResult.findings.onLine", { line: f.line })}
								>
									<td colSpan={4} className="px-3 py-1.5 font-sans">
										<FindingNote finding={f} compact onReply={onReply} />
									</td>
								</tr>
							)),
						])}
					</tbody>
				</table>
			</ScrollArea>
		</figure>
	);
}

/**
 * One element of the hub's catalog (ADR-0038 amendment 2), drawn with the design system. With `onReply` a finding and a
 * hunk offer Reply, which quotes them in the thread's composer.
 */
export function ResultElementView({
	element,
	onReply,
}: {
	element: ResultElement;
	onReply?: OnReply;
}) {
	switch (element.kind) {
		case "text":
			return <Markdown body={element.body} labels={markdownLabels()} />;
		case "list":
			return <ListRows rows={element.rows} />;
		case "diagram":
			return (
				<figure className="flex min-w-0 flex-col gap-1.5">
					<Markdown body={element.body} labels={markdownLabels()} />
					<figcaption className="text-ink-muted text-xs">{element.caption}</figcaption>
				</figure>
			);
		case "code":
			return (
				<figure className="flex min-w-0 flex-col gap-1">
					<figcaption className="font-mono text-ink-muted text-xs">{element.location}</figcaption>
					<Markdown body={element.body} labels={markdownLabels()} />
				</figure>
			);
		case "diff":
			return <DiffView diff={element.diff} onReply={onReply} />;
		case "finding":
			return <FindingNote finding={element.finding} onReply={onReply} />;
		case "facts":
			return (
				<dl
					aria-label={element.title ?? undefined}
					className="grid grid-cols-[max-content_1fr] gap-x-4 gap-y-1 text-sm"
				>
					{element.facts.map((fact) => [
						<dt key={`${fact.label}-l`} className="text-ink-muted">
							{fact.label}
						</dt>,
						<dd key={`${fact.label}-v`} className="break-words text-ink">
							{fact.link ? (
								<a
									href={fact.link}
									target="_blank"
									rel="noopener noreferrer"
									className="text-accent-strong underline"
								>
									{fact.value}
								</a>
							) : (
								fact.value
							)}
						</dd>,
					])}
				</dl>
			);
	}
}
