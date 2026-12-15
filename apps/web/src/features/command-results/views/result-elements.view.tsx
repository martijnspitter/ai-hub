import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { Badge } from "@/shared/ui/badge";
import { Markdown } from "@/shared/ui/markdown";
import { ReferenceLink } from "@/shared/ui/reference-link";
import { ReferenceTag } from "@/shared/ui/reference-tag";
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
	return (
		<ReferenceTag tag={reference.tag} itemKey={reference.reference.key}>
			<ReferenceLink reference={reference.reference} className="hover:underline" />
		</ReferenceTag>
	);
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

/** A finding as a note: severity, where, what, and why. `compact` leaves out the location (it sits on its line). */
function FindingNote({ finding, compact }: { finding: ResultFinding; compact?: boolean }) {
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
			</div>
			<Markdown body={finding.note} labels={markdownLabels()} className="text-ink-muted text-sm" />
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
function DiffView({ diff }: { diff: ResultDiff }) {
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
								<td className="whitespace-pre pr-4 pl-1 text-code-foreground">{row.text}</td>
							</tr>,
							...row.findings.map((f) => (
								<tr
									key={`${row.key}-${f.key}`}
									aria-label={translate("commandResult.findings.onLine", { line: f.line })}
								>
									<td colSpan={4} className="px-3 py-1.5 font-sans">
										<FindingNote finding={f} compact />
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

/** One element of the hub's catalog (ADR-0038 amendment 2), drawn with the design system. */
export function ResultElementView({ element }: { element: ResultElement }) {
	switch (element.kind) {
		case "text":
			return <Markdown body={element.body} labels={markdownLabels()} />;
		case "list":
			return <ListRows rows={element.rows} />;
		case "diagram":
			return (
				<figure className="flex min-w-0 flex-col gap-1.5">
					<Markdown body={`\`\`\`mermaid\n${element.source}\n\`\`\``} labels={markdownLabels()} />
					<figcaption className="text-ink-muted text-xs">{element.caption}</figcaption>
				</figure>
			);
		case "code":
			return (
				<Markdown
					body={`\`\`\`${element.language}\n${element.code}\n\`\`\``}
					labels={markdownLabels()}
				/>
			);
		case "diff":
			return <DiffView diff={element.diff} />;
		case "finding":
			return <FindingNote finding={element.finding} />;
		case "facts":
			return (
				<dl className="grid grid-cols-[max-content_1fr] gap-x-4 gap-y-1 text-sm">
					{element.facts.map((fact) => [
						<dt key={`${fact.label}-l`} className="text-ink-muted">
							{fact.label}
						</dt>,
						<dd key={`${fact.label}-v`} className="text-ink">
							{fact.value}
						</dd>,
					])}
				</dl>
			);
	}
}
