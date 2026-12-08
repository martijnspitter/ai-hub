// A ```mermaid or ```vega-lite block drawn as a diagram or chart (ADR-0026). The library loads only when a message
// has such a block. Until it's drawn, and when it can't be, the block shows as code; a failure adds a short note.
// A drawn block has an expand button (top right on hover and focus, always on touch) that opens it in the viewer.
import { createContext, type ReactNode, use, useId, useRef } from "react";
import type { VisualizationKind } from "../lib/visualizations";
import { Icon } from "./icon";
import { Tooltip } from "./tooltip";
import { useVisualizationDrawing } from "./use-visualization-drawing";

/** Translated notes for blocks that aren't drawn; shared never translates itself. */
export interface VisualizationLabels {
	/** The Mermaid diagram can't be drawn; `reason` is what Mermaid said (its first line), so a failure is never silent. */
	readonly diagramFailed: (reason: string) => string;
	/** The Vega-Lite spec is invalid. */
	readonly chartFailed: string;
	/** The Vega-Lite spec loads data or links from outside the message. */
	readonly chartRefused: string;
	/** The expand button, by kind: "Expand diagram", "Expand chart". */
	readonly expand: (kind: VisualizationKind) => string;
}

/** What expanding means, supplied by the app (through actions): the viewer, and which block the keys refer to. */
interface VisualizationHost {
	/** Opens the block in the full-screen viewer. */
	readonly expand: (kind: VisualizationKind, source: string) => void;
	/** The block under the pointer or focus is the one `shift+f` expands; `null` when none is. */
	readonly select: (
		selection: { id: string; kind: VisualizationKind; source: string } | null,
	) => void;
}

const VisualizationHostContext = createContext<VisualizationHost | null>(null);

export function VisualizationHostProvider({
	host,
	children,
}: {
	host: VisualizationHost;
	children: ReactNode;
}) {
	return <VisualizationHostContext value={host}>{children}</VisualizationHostContext>;
}

export interface VisualizationProps {
	readonly kind: VisualizationKind;
	/** The text of the fenced block. */
	readonly source: string;
	readonly labels: VisualizationLabels;
	/** The block as code: shown while drawing and when it can't be drawn. */
	readonly children: ReactNode;
}

export function Visualization({ kind, source, labels, children }: VisualizationProps) {
	const container = useRef<HTMLDivElement>(null);
	const selectionId = useId();
	const host = use(VisualizationHostContext);
	const { state, reason } = useVisualizationDrawing(container, kind, source);

	const note =
		state === "refused"
			? labels.chartRefused
			: state === "failed"
				? kind === "mermaid"
					? labels.diagramFailed(reason)
					: labels.chartFailed
				: undefined;
	const select = () => host?.select({ id: selectionId, kind, source });
	const deselect = () => host?.select(null);
	return (
		<figure
			className="group relative flex flex-col gap-1"
			onPointerEnter={select}
			onPointerLeave={deselect}
			onFocus={select}
			onBlur={deselect}
		>
			<div
				ref={container}
				data-visualization={kind}
				data-state={state}
				className="overflow-x-auto [&_svg]:h-auto [&_svg]:max-w-full"
			/>
			{host && state === "drawn" && (
				<div className="absolute top-1 right-1 opacity-0 transition-opacity focus-within:opacity-100 group-hover:opacity-100 [@media(hover:none)]:opacity-100">
					<Tooltip label={labels.expand(kind)}>
						<button
							type="button"
							aria-label={labels.expand(kind)}
							onClick={() => host.expand(kind, source)}
							className="flex size-8 items-center justify-center rounded-control border border-line bg-surface text-ink-muted hover:bg-hover hover:text-ink focus-visible:outline-2 focus-visible:outline-focus [@media(pointer:coarse)]:size-11"
						>
							<Icon name="expand" />
						</button>
					</Tooltip>
				</div>
			)}
			{note && <p className="text-danger text-sm">{note}</p>}
			{state !== "drawn" && children}
		</figure>
	);
}
