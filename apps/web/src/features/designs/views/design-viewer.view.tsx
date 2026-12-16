import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { CommandLink } from "@/shared/ui/command-link";
import { Icon } from "@/shared/ui/icon";
import { SandboxedFrame } from "@/shared/ui/sandboxed-frame";
import { ScrollArea } from "@/shared/ui/scroll-area";
import { Tooltip } from "@/shared/ui/tooltip";
import type {
	DesignLinkViewModel,
	DesignViewerHandlers,
	DesignViewerViewModel,
} from "../types/design.types";
import { useDesignViewer } from "../use-cases/use-design-viewer.use-case";

const chip =
	"inline-flex min-h-8 items-center rounded-control border px-2.5 py-1 text-sm transition-colors focus-visible:outline-2 focus-visible:outline-focus focus-visible:outline-offset-2 max-md:min-h-11";
const chipIdle = "border-line bg-surface text-ink hover:bg-hover";
const chipOn = "border-accent bg-accent-soft font-medium text-accent-strong";

/** A row of links to other variants or versions of the design: the current one is marked. */
function LinkRow({
	label,
	links,
	name,
}: {
	label: string;
	links: readonly DesignLinkViewModel[];
	name: string;
}) {
	if (links.length === 0) {
		return null;
	}
	return (
		<nav
			aria-label={label}
			data-design-links={name}
			className="flex flex-wrap items-center gap-1.5"
		>
			{links.map((link) => (
				<CommandLink
					key={link.id}
					href={link.href}
					exact
					className={cx(chip, link.current ? chipOn : chipIdle)}
					{...(link.current ? { "aria-current": "page" as const } : {})}
				>
					{link.label}
				</CommandLink>
			))}
		</nav>
	);
}

/** The width presets: hidden on a phone, where the design always fills the screen. */
function WidthsView({
	viewModel,
	handlers,
}: {
	viewModel: DesignViewerViewModel;
	handlers: DesignViewerHandlers;
}) {
	return (
		// biome-ignore lint/a11y/useSemanticElements: a group of toggle buttons, not a form fieldset
		<div
			role="group"
			aria-label={translate("designs.viewer.widths")}
			className="flex gap-1.5 max-md:hidden"
		>
			{viewModel.widths.map((width) => (
				<Tooltip key={width.id} label={width.hint}>
					<button
						type="button"
						aria-pressed={width.pressed}
						onClick={() => handlers.onWidth(width.id)}
						className={cx(chip, width.pressed ? chipOn : chipIdle)}
					>
						{width.label}
					</button>
				</Tooltip>
			))}
		</div>
	);
}

const pageHeight = "md:h-[calc(100dvh-17rem)] md:min-h-96";

function FramesView({
	viewModel,
	heightClass,
}: {
	viewModel: DesignViewerViewModel;
	heightClass: string;
}) {
	const fixed = viewModel.frameWidth !== null;
	const comparing = viewModel.frames.length > 1;
	return (
		<ScrollArea
			axis="x"
			surface="sunken"
			data-design-frames={viewModel.frames.length}
			className={cx("rounded-panel bg-surface-sunken max-md:flex-1", heightClass)}
			viewportClassName="flex gap-4 p-3 max-md:p-0"
		>
			{viewModel.frames.map((frame) => (
				<figure
					key={frame.key}
					data-design-frame={frame.key}
					style={viewModel.frameWidth ? { width: viewModel.frameWidth } : {}}
					className={cx(
						"m-0 flex min-h-0 flex-col gap-1.5 max-md:!w-full",
						fixed ? "shrink-0 first:ml-auto last:mr-auto" : "min-w-0 flex-1",
						comparing && !fixed && "min-w-72",
					)}
				>
					{frame.caption && (
						<figcaption className="font-medium text-ink-muted text-xs">{frame.caption}</figcaption>
					)}
					<div className="min-h-0 flex-1 overflow-hidden rounded-panel border border-line bg-[white]">
						<SandboxedFrame
							src={frame.src}
							title={frame.title}
							escapedLabel={translate("designs.frame.escaped")}
						/>
					</div>
				</figure>
			))}
		</ScrollArea>
	);
}

/**
 * The full-size view's content (ADR-0039): the name and where it comes from, that it is agent-made and for looking, the
 * width presets, variants, versions and comparison, and the frame (or two). Pure over its view model, so the workshop
 * draws it with sample data.
 */
export function DesignViewerBodyView({
	viewModel,
	handlers,
	frameHeightClass = pageHeight,
}: {
	viewModel: DesignViewerViewModel;
	handlers: DesignViewerHandlers;
	/** How tall the frames are: the page's own height by default, a fixed one where the page is not the viewport. */
	frameHeightClass?: string;
}) {
	if (viewModel.state === "loading") {
		return <p className="p-4 text-ink-muted">{translate("designs.viewer.loading")}</p>;
	}
	if (viewModel.state === "failed") {
		return (
			<p role="alert" className="p-4 text-danger">
				{translate("designs.viewer.failed")}
			</p>
		);
	}
	return (
		<div className="flex min-h-0 flex-col gap-3 max-md:flex-1">
			<header className="flex flex-col gap-0.5">
				<h1 className="font-semibold text-xl">{viewModel.title}</h1>
				{viewModel.rationale && <p className="text-ink-muted text-sm">{viewModel.rationale}</p>}
				<p className="text-ink-muted text-xs">{viewModel.meta}</p>
			</header>
			<p
				data-design-notice
				className="rounded-control border border-line bg-surface-sunken px-3 py-1.5 text-ink-muted text-sm"
			>
				{translate("designs.viewer.notice")}
			</p>
			<div className="flex flex-wrap items-center gap-x-5 gap-y-2">
				<WidthsView viewModel={viewModel} handlers={handlers} />
				<LinkRow
					label={translate("designs.viewer.variants")}
					links={viewModel.variants}
					name="variants"
				/>
				{viewModel.versionLabel && (
					<span className="text-ink-muted text-sm">{viewModel.versionLabel}</span>
				)}
				<LinkRow
					label={translate("designs.viewer.versions")}
					links={viewModel.versions}
					name="versions"
				/>
				{viewModel.versions.length > 1 && (
					<button
						type="button"
						aria-pressed={viewModel.compare.on}
						disabled={!viewModel.compare.available}
						title={
							viewModel.compare.available ? undefined : translate("designs.viewer.compareNone")
						}
						onClick={handlers.onToggleCompare}
						className={cx(
							chip,
							viewModel.compare.on ? chipOn : chipIdle,
							"disabled:pointer-events-none disabled:opacity-50",
						)}
					>
						{translate("designs.viewer.compare")}
					</button>
				)}
			</div>
			{viewModel.state === "withdrawn" ? (
				<p className="rounded-panel border border-line border-dashed p-6 text-ink-muted">
					{translate("designs.viewer.withdrawn")}
				</p>
			) : (
				<FramesView viewModel={viewModel} heightClass={frameHeightClass} />
			)}
		</div>
	);
}

/**
 * A design full size, in the app (`/designs/:id`, #786): not in the thread, so the thread's own keys and scroll stay
 * where they were. On a phone it is the whole screen, with the width presets hidden. Back leads to the thread.
 */
export function DesignViewerView({
	artifactId,
	variantIds,
}: {
	artifactId: string;
	variantIds: readonly string[];
}) {
	const { viewModel, handlers } = useDesignViewer(artifactId, variantIds);
	return (
		<section
			aria-label={translate("designs.viewer.label")}
			data-design-viewer
			className="flex flex-col gap-3 max-md:fixed max-md:inset-0 max-md:z-30 max-md:bg-surface max-md:p-3"
		>
			<nav className="flex items-center">
				{viewModel.threadHref && (
					<CommandLink
						href={viewModel.threadHref}
						className="inline-flex items-center gap-1.5 rounded-control py-1 pr-2 text-ink-muted text-sm hover:text-ink focus-visible:outline-2 focus-visible:outline-focus focus-visible:outline-offset-2 max-md:min-h-11"
					>
						<Icon name="back" />
						{translate("designs.viewer.back")}
					</CommandLink>
				)}
			</nav>
			<DesignViewerBodyView viewModel={viewModel} handlers={handlers} />
		</section>
	);
}
