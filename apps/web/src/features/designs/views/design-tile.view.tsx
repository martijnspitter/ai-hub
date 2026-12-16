import { translate } from "@/core/i18n/translate";
import { Badge } from "@/shared/ui/badge";
import { CommandLink } from "@/shared/ui/command-link";
import { SandboxedFrame } from "@/shared/ui/sandboxed-frame";
import {
	type DesignCardEntry,
	type DesignTileViewModel,
	previewViewport,
} from "../types/design.types";
import { useDesignTile } from "../use-cases/use-design-tile.use-case";

const previewBox = "aspect-[8/5] border-line border-b";

/** What stands where the live preview would be: the design is still being read, couldn't be, or was taken back. */
function Placeholder({ tile }: { tile: DesignTileViewModel }) {
	return (
		<div
			className={`${previewBox} flex flex-col items-center justify-center gap-1 bg-surface-sunken p-3 text-center text-ink-muted text-sm`}
		>
			{tile.state === "withdrawn" ? (
				<>
					<Badge>{translate("designs.tile.withdrawn")}</Badge>
					<span>{translate("designs.tile.withdrawnHint")}</span>
				</>
			) : tile.state === "failed" ? (
				<span role="alert">{translate("designs.tile.failed")}</span>
			) : (
				<span>{translate("designs.tile.loading")}</span>
			)}
		</div>
	);
}

/**
 * One variant of a `design@1` card (ADR-0039): its live preview, inert and scaled into the card, with its name and
 * rationale. A click anywhere on the tile (the name is the link, stretched over it) opens the design full size; a
 * withdrawn design has no frame and no link. Pure over its view model, so the workshop draws every state.
 */
export function DesignTileBodyView({ tile }: { tile: DesignTileViewModel }) {
	return (
		<article
			data-design-tile={tile.id}
			data-state={tile.state}
			className="group relative flex min-w-0 flex-col overflow-hidden rounded-panel border border-line bg-surface focus-within:outline-2 focus-within:outline-focus focus-within:outline-offset-2"
		>
			{tile.src ? (
				<SandboxedFrame
					src={tile.src}
					title={translate("designs.tile.preview", { name: tile.name })}
					escapedLabel={translate("designs.frame.escaped")}
					preview={previewViewport}
					className={previewBox}
				/>
			) : (
				<Placeholder tile={tile} />
			)}
			<div className="flex flex-col gap-0.5 p-3">
				{tile.state === "withdrawn" ? (
					<h4 className="font-medium text-ink-muted text-sm">{tile.name}</h4>
				) : (
					<h4 className="font-medium text-sm">
						<CommandLink
							href={tile.href}
							aria-label={tile.openLabel}
							className="after:absolute after:inset-0 hover:underline focus-visible:outline-none"
						>
							{tile.name}
						</CommandLink>
					</h4>
				)}
				{tile.rationale && <p className="text-ink-muted text-sm">{tile.rationale}</p>}
			</div>
		</article>
	);
}

/** A variant of a card: reads its artifact, then draws the tile. */
export function DesignTileView({
	entry,
	siblings,
}: {
	entry: DesignCardEntry;
	siblings: readonly string[];
}) {
	const { viewModel } = useDesignTile(entry, siblings);
	return <DesignTileBodyView tile={viewModel} />;
}
