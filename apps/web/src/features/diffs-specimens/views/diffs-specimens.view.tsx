import { translate } from "@/core/i18n/translate";
import { DiffCardBodyView } from "@/features/diff-card";
import { DiffBodyView, type DiffViewHandlers } from "@/features/diffs";
import { useDiffsSpecimens } from "../use-cases/use-diffs-specimens.use-case";

/** What the specimens' controls do: nothing. */
const noHandlers: DiffViewHandlers = {
	onToggleMode: () => undefined,
	onToggleViewed: () => undefined,
	onSelectLine: () => undefined,
	onSelectHunk: () => undefined,
	onChangeDraft: () => undefined,
	onFocusBox: () => undefined,
	onAsk: () => undefined,
	onComment: () => undefined,
	onCancel: () => undefined,
	onOpenPicker: () => undefined,
	onCompare: () => undefined,
	onOpenConnections: () => undefined,
	onCopyCommand: async () => true,
};

/**
 * The diff view (#443, ADR-0036) in the workshop: the `diff@1` card, the tree and stream, the panel, the collapsed files
 * and a phone, from the live views with sample data.
 */
export function DiffsSpecimensView() {
	const { viewModel } = useDiffsSpecimens();
	return (
		<section
			id="workshop-diffs"
			aria-labelledby="ws-diffs"
			data-specimen="ws-diffs"
			className="flex flex-col gap-8"
		>
			<header className="flex flex-col gap-0.5 border-line border-b pb-1">
				<h2 id="ws-diffs" className="font-semibold text-lg">
					{viewModel.title}
				</h2>
				<p className="max-w-5xl text-ink-muted text-sm">{viewModel.description}</p>
			</header>
			<div data-specimen-part="card" className="flex flex-col gap-1.5">
				<p className="font-medium text-ink-muted text-xs">{translate("diffs.specimens.card")}</p>
				<DiffCardBodyView card={viewModel.card} onOpen={() => undefined} />
			</div>
			{viewModel.specimens.map((specimen) => (
				<div key={specimen.key} data-specimen-part={specimen.key} className="flex flex-col gap-1.5">
					<p className="font-medium text-ink-muted text-xs">{specimen.caption}</p>
					<div
						className={`flex min-h-0 flex-col overflow-clip rounded-panel border border-line bg-surface ${specimen.frame}`}
					>
						<DiffBodyView
							viewModel={specimen.viewModel}
							handlers={noHandlers}
							surface={specimen.surface}
						/>
					</div>
				</div>
			))}
		</section>
	);
}
