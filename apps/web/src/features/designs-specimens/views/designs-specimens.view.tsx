import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import {
	DesignTileBodyView,
	DesignViewerBodyView,
	type DesignViewerHandlers,
} from "@/features/designs";
import { useDesignsSpecimens } from "../use-cases/use-designs-specimens.use-case";

/** What the specimens' controls do: nothing. */
const noHandlers: DesignViewerHandlers = {
	onWidth: () => undefined,
	onToggleCompare: () => undefined,
};

/** A specimen with its caption, in a hairline frame. */
function Frame({
	caption,
	part,
	className,
	children,
}: {
	caption: string;
	part: string;
	className?: string;
	children: ReactNode;
}) {
	return (
		<div data-frame={part} className="flex min-w-0 flex-col gap-1.5">
			<p className="font-medium text-ink-muted text-xs">{caption}</p>
			<div className={className ?? "overflow-clip rounded-panel border border-line p-4"}>
				{children}
			</div>
		</div>
	);
}

function Heading({ title, description }: { title: string; description: string }) {
	return (
		<div className="flex flex-col gap-1">
			<h3 className="font-semibold text-base">{title}</h3>
			<p className="max-w-5xl text-ink-muted text-sm">{description}</p>
		</div>
	);
}

/**
 * Designs (#786, ADR-0039), in the workshop: the `design@1` card with its previews, a tile in each state and the
 * full-size view. Drawn from the live views with sample data.
 */
export function DesignsSpecimensView() {
	const { viewModel } = useDesignsSpecimens();
	return (
		<section
			id="workshop-designs"
			aria-labelledby="ws-designs"
			data-specimen="ws-designs"
			className="flex flex-col gap-8"
		>
			<header className="flex flex-col gap-0.5 border-line border-b pb-1">
				<h2 id="ws-designs" className="font-semibold text-lg">
					{viewModel.title}
				</h2>
				<p className="max-w-5xl text-ink-muted text-sm">{viewModel.description}</p>
			</header>
			<section
				aria-label={translate("designs.specimens.card")}
				data-specimen-part="card"
				className="flex flex-col gap-4"
			>
				<Heading
					title={translate("designs.specimens.card")}
					description={translate("designs.specimens.card.description")}
				/>
				<div className="grid max-w-5xl grid-cols-3 gap-3">
					{viewModel.card.map((tile) => (
						<DesignTileBodyView key={tile.id} tile={tile} />
					))}
				</div>
			</section>
			<section
				aria-label={translate("designs.specimens.states")}
				data-specimen-part="states"
				className="flex flex-col gap-4"
			>
				<Heading
					title={translate("designs.specimens.states")}
					description={translate("designs.specimens.states.description")}
				/>
				<div className="grid max-w-5xl grid-cols-2 gap-4 lg:grid-cols-4">
					{viewModel.states.map((state) => (
						<Frame key={state.key} caption={state.caption} part={state.key} className="">
							<DesignTileBodyView tile={state.tile} />
						</Frame>
					))}
				</div>
			</section>
			<section
				aria-label={translate("designs.specimens.viewer")}
				data-specimen-part="viewer"
				className="flex flex-col gap-4"
			>
				<Heading
					title={translate("designs.specimens.viewer")}
					description={translate("designs.specimens.viewer.description")}
				/>
				<div className="flex max-w-6xl flex-col gap-4">
					{viewModel.viewers.map((specimen) => (
						<Frame key={specimen.key} caption={specimen.caption} part={specimen.key}>
							<DesignViewerBodyView
								viewModel={specimen.viewModel}
								handlers={noHandlers}
								frameHeightClass="h-80"
							/>
						</Frame>
					))}
				</div>
			</section>
		</section>
	);
}
