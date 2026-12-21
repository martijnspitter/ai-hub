import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { CopyButton } from "@/shared/ui/copy-button";
import type {
	ComparisonHeaderViewModel,
	ComparisonProblemViewModel,
	DiffComparisonHandlers,
	DiffComparisonViewModel,
} from "../types/diff-comparison.types";

const link =
	"inline-flex items-center gap-1 rounded-control font-medium text-accent-strong hover:underline focus-visible:outline-2 focus-visible:outline-focus max-md:min-h-11";

/** What an open comparison is: "Changes since v1", the way back to the whole version, and that its lines take no comments. */
function ComparisonHeader({ header }: { header: ComparisonHeaderViewModel }) {
	return (
		<section
			aria-label={header.title}
			data-diff-comparison="header"
			className="flex flex-col gap-0.5 border-line border-b bg-accent-soft px-3 py-2 text-xs"
		>
			<div className="flex flex-wrap items-center gap-x-3 gap-y-1">
				<h2 className="font-semibold text-ink text-sm">{header.title}</h2>
				<CommandLink href={header.backHref} exact className={link}>
					{header.backLabel}
				</CommandLink>
			</div>
			<p className="text-ink-muted">{header.note}</p>
		</section>
	);
}

/** The hub's refusal, said where the comparison would have been: what it says, its hint and the one thing to do about it. */
function ComparisonProblem({
	problem,
	handlers,
}: {
	problem: ComparisonProblemViewModel;
	handlers: DiffComparisonHandlers;
}) {
	return (
		<section
			role="alert"
			aria-label={translate("diffComparisons.problem")}
			data-diff-comparison="problem"
			className={cx(
				"flex flex-col gap-2 border-line border-b bg-danger-soft px-3 py-2 text-sm",
				"[&_code]:font-mono [&_code]:text-xs",
			)}
		>
			<p className="font-medium text-danger">{problem.title}</p>
			{problem.hint && <p className="text-ink">{problem.hint}</p>}
			{problem.command && (
				<div className="flex flex-wrap items-center gap-2">
					<code className="min-w-0 break-all rounded-control bg-surface px-2 py-1 text-ink">
						{problem.command}
					</code>
					<CopyButton
						value={problem.command}
						label={translate("diffComparisons.copy")}
						copiedLabel={translate("diffComparisons.copied")}
						onCopy={handlers.onCopyCommand}
						aria-label={translate("diffComparisons.copyCommand")}
						className="min-h-7 px-2 py-0 text-xs max-md:min-h-11"
					/>
				</div>
			)}
			{problem.remedy === "connections" && (
				<div>
					<Button
						onClick={handlers.onOpenConnections}
						className="min-h-7 px-2 py-0 text-xs max-md:min-h-11"
					>
						{translate("diffComparisons.openConnections")}
					</Button>
				</div>
			)}
			{problem.remedy === "retry" && (
				<div>
					<Button
						onClick={() => handlers.onCompare(problem.from)}
						className="min-h-7 px-2 py-0 text-xs max-md:min-h-11"
					>
						{translate("diffComparisons.retry")}
					</Button>
				</div>
			)}
		</section>
	);
}

/** Under the header: what an open comparison says about itself, and the hub's last refusal. Nothing when there is neither. */
export function DiffComparisonNoticeView({
	comparison,
	handlers,
}: {
	comparison: DiffComparisonViewModel;
	handlers: DiffComparisonHandlers;
}) {
	return (
		<>
			{comparison.header && <ComparisonHeader header={comparison.header} />}
			{comparison.problem && <ComparisonProblem problem={comparison.problem} handlers={handlers} />}
		</>
	);
}
