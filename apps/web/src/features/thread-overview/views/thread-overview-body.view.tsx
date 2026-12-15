import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { ActedNoteView } from "@/features/agent";
import { ReferencesBodyView } from "@/features/references";
import { cx } from "@/shared/lib/cx";
import { AvatarRow } from "@/shared/ui/avatar-row";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { FoldStack } from "@/shared/ui/fold-stack";
import { Icon } from "@/shared/ui/icon";
import { IconButton } from "@/shared/ui/icon-button";
import { Popover } from "@/shared/ui/popover";
import { ScrollArea } from "@/shared/ui/scroll-area";
import { SegmentedBar } from "@/shared/ui/segmented-bar";
import { Tabs } from "@/shared/ui/tabs";
import type {
	AgentRowViewModel,
	AgentsTagViewModel,
	OverviewSectionId,
	SectionViewModel,
	ThreadOverviewViewModel,
	WaitingOnYouTagViewModel,
} from "../types/overview.types";

export interface OverviewHandlers {
	readonly onToggleFold: (foldKey: string) => void;
	readonly onCopyTail: (sessionId: string, runnerName: string, viewers: readonly string[]) => void;
	readonly onRetry: () => void;
	readonly onJump: (messageId: string) => void;
	readonly onAddSomeone: () => void;
	readonly onHide?: (() => void) | undefined;
}

const emptyClass = "text-ink-muted text-sm";

/**
 * The thread panel, as the thread overview says it (#390, #652): beside the thread a head (the status, tags for the
 * agents and what waits on you, the people, the goal) above the sections Progress and Links, which fold; on a phone
 * (`segments`) the sections are the sheet's segments and the sheet's own title says "Overview". A section with nothing
 * is left out. Everything it shows comes in the viewModel; a read that has nothing yet says so, and a failed one says
 * that and offers to try again.
 */
export function ThreadOverviewBodyView({
	viewModel,
	handlers,
	layout,
}: {
	viewModel: ThreadOverviewViewModel;
	handlers: OverviewHandlers;
	layout: "sections" | "segments";
}) {
	const hide = handlers.onHide && (
		<IconButton
			icon="panelRightClose"
			label={translate("overview.hide")}
			hint={translate("overview.hide.hint")}
			expanded
			onClick={handlers.onHide}
		/>
	);
	if (viewModel.status !== "ready") {
		return (
			<div className="flex items-start gap-2">
				{viewModel.status === "loading" ? (
					<p role="status" className={cx(emptyClass, "min-w-0 flex-1")}>
						{translate("overview.loading")}
					</p>
				) : (
					<div role="alert" className="flex min-w-0 flex-1 flex-col items-start gap-2 text-sm">
						<p className="text-ink-muted">{translate("overview.failed")}</p>
						<Button variant="secondary" onClick={handlers.onRetry}>
							{translate("common.retry")}
						</Button>
					</div>
				)}
				{hide}
			</div>
		);
	}
	const bodies: Record<OverviewSectionId, ReactNode> = {
		progress: <ProgressBody viewModel={viewModel} onJump={handlers.onJump} />,
		references: <ReferencesBody viewModel={viewModel} />,
	};
	const head = (
		<SummaryHead
			viewModel={viewModel}
			handlers={handlers}
			hide={hide}
			title={layout === "sections"}
		/>
	);
	if (layout === "segments") {
		const [only] = viewModel.sections;
		return (
			<div className="flex min-h-0 flex-1 flex-col">
				<div className="flex-none pb-3">{head}</div>
				{viewModel.sections.length === 1 && only ? (
					<ScrollArea
						data-segment-body
						className="flex-1"
						viewportClassName="flex flex-col gap-2 pb-6"
					>
						{bodies[only]}
					</ScrollArea>
				) : (
					viewModel.sections.length > 1 && (
						<Tabs
							aria-label={translate("overview.segments")}
							className="flex min-h-0 flex-1 flex-col"
							panelScrolls
							tabs={viewModel.sections.map((id) => ({
								value: id,
								label: translate(`overview.segment.${id}`),
								content: <div className="flex flex-col gap-2 pb-6">{bodies[id]}</div>,
							}))}
						/>
					)
				)}
			</div>
		);
	}
	return (
		<FoldStack
			head={head}
			sections={viewModel.sections.map((id) => {
				const section: SectionViewModel = viewModel[id];
				return {
					id,
					title: section.title,
					folded: section.folded,
					foldLabel: translate("overview.fold", { title: section.title }),
					onToggle: () => handlers.onToggleFold(section.foldKey),
					foldedSummary: id === "progress" ? <ProgressGlance viewModel={viewModel} /> : undefined,
					body: bodies[id],
				};
			})}
		/>
	);
}

/**
 * The head (#549, #652): one row, "Overview", the status and the hide button, each centred in the icon button's
 * height; the tags under it, the people, the goal. On a phone the sheet's title is "Overview" already: the row starts
 * with the status.
 */
function SummaryHead({
	viewModel,
	handlers,
	hide,
	title,
}: {
	viewModel: ThreadOverviewViewModel;
	handlers: OverviewHandlers;
	hide: ReactNode;
	title: boolean;
}) {
	const { status, agents, waitingOnYou, goal } = viewModel.summary;
	return (
		<section
			aria-label={translate("overview.summary")}
			data-section="summary"
			data-status={status.id}
			className="flex flex-col gap-2 text-sm"
		>
			<div data-item="row" className="flex h-8 items-center gap-2">
				{title && (
					<h2
						data-item="title"
						className="flex h-8 min-w-0 flex-1 items-center font-semibold leading-none"
					>
						{translate("overview.title")}
					</h2>
				)}
				<Badge tone={status.tone} className="flex-none" data-item="status">
					<Icon name={status.icon} className="size-3" />
					{status.label}
				</Badge>
				{hide}
			</div>
			<div data-item="tags" className="flex flex-wrap items-center gap-1.5">
				<AgentsTag tag={agents} onCopyTail={handlers.onCopyTail} />
				{waitingOnYou && <WaitingOnYouTag tag={waitingOnYou} onJump={handlers.onJump} />}
			</div>
			<AvatarRow {...viewModel.people} className="-my-0.5">
				<Button
					variant="ghost"
					className="px-2 py-0.5 text-xs max-md:min-h-11"
					disabled={!viewModel.canAddSomeone}
					onClick={handlers.onAddSomeone}
				>
					{translate("overview.people.add")}
				</Button>
			</AvatarRow>
			<p
				data-item="goal"
				className={cx("line-clamp-2 break-words", !goal.text && "text-ink-muted text-xs")}
			>
				{goal.text ?? goal.empty}
			</p>
			{viewModel.nothing && (
				<p data-item="nothing" className={cx(emptyClass, "pt-1")}>
					{viewModel.nothing}
				</p>
			)}
		</section>
	);
}

const tagButtonClass =
	"inline-flex rounded-full focus-visible:outline-2 focus-visible:outline-focus focus-visible:outline-offset-2 max-md:min-h-11 max-md:items-center";

/**
 * `Agents: 3 · 1 working`: neutral, amber when one is stalled, red when one failed; a button with their lines when
 * there are any, those in a turn first, a swarm's sub-agents under their lead.
 */
function AgentsTag({
	tag,
	onCopyTail,
}: {
	tag: AgentsTagViewModel;
	onCopyTail: (sessionId: string, runnerName: string, viewers: readonly string[]) => void;
}) {
	const badge = (
		<Badge tone={tag.tone} data-tag="agents" data-tone={tag.tone}>
			{tag.icon && <Icon name={tag.icon} className="size-3" />}
			{tag.label}
		</Badge>
	);
	if (tag.count === 0) {
		return badge;
	}
	return (
		<Popover
			trigger={
				<button type="button" className={tagButtonClass}>
					{badge}
				</button>
			}
			title={tag.title}
		>
			<ul aria-live="polite" className="flex flex-col gap-1.5">
				{tag.rows.map((row) => (
					<li key={row.id} data-state={row.kind} className="flex flex-col gap-1.5 text-sm">
						<span
							className={cx(
								"flex items-start gap-2",
								row.kind === "failed" && "text-danger",
								row.kind === "idle" && "text-ink-muted",
							)}
						>
							<StateDot kind={row.kind} />
							<span className="flex min-w-0 flex-wrap items-center gap-x-2">
								<span>{row.text}</span>
								{row.queued && <span className="text-ink-muted">{row.queued}</span>}
								{row.note && <span className="text-ink-muted text-xs">{row.note}</span>}
								<ActedNoteView note={row.copyTail?.actedNote} />
								{row.copyTail && (
									<Button
										variant="ghost"
										className="px-2 py-0.5 text-xs"
										onClick={() =>
											row.copyTail &&
											onCopyTail(
												row.copyTail.sessionId,
												row.copyTail.runnerName ?? "",
												row.copyTail.viewers,
											)
										}
									>
										{row.copyTail.label}
									</Button>
								)}
							</span>
						</span>
						{row.subAgents.length > 0 && (
							<ul data-item="sub-agents" className="flex flex-col gap-1.5 pl-4">
								{row.subAgents.map((sub) => (
									<li
										key={sub.id}
										data-state={sub.kind}
										data-sub-agent
										className="flex items-start gap-2"
									>
										<StateDot kind={sub.kind} />
										<span className="min-w-0">{sub.text}</span>
									</li>
								))}
							</ul>
						)}
					</li>
				))}
			</ul>
		</Popover>
	);
}

/** An agent's state as a dot beside its line: red failed, amber stalled, muted when idle, else the accent. */
function StateDot({ kind }: { kind: AgentRowViewModel["kind"] }) {
	return (
		<span
			aria-hidden="true"
			className={cx(
				"mt-1.5 size-2 shrink-0 rounded-full",
				kind === "failed"
					? "bg-danger"
					: kind === "stalled"
						? "bg-warning"
						: kind === "idle"
							? "bg-ink-muted"
							: "bg-accent",
			)}
		/>
	);
}

/** `Waiting on you: 1`, a button that jumps to the first message that waits on you. */
function WaitingOnYouTag({
	tag,
	onJump,
}: {
	tag: WaitingOnYouTagViewModel;
	onJump: (messageId: string) => void;
}) {
	const badge = (
		<Badge tone="warning" data-tag="waiting-on-you">
			<Icon name="waiting" className="size-3" />
			{tag.label}
		</Badge>
	);
	const { messageId } = tag;
	if (messageId === null) {
		return badge;
	}
	return (
		<button type="button" className={tagButtonClass} onClick={() => onJump(messageId)}>
			{badge}
		</button>
	);
}

/** Progress folded: its counts and bar sit under the header, the glance the section is for. */
function ProgressGlance({ viewModel }: { viewModel: ThreadOverviewViewModel }) {
	const { progress } = viewModel.progress;
	if (!progress) {
		return null;
	}
	return (
		<div data-glance="progress" className="flex flex-col gap-1 font-normal text-ink-muted text-xs">
			<span className="truncate">{progress.line}</span>
			<SegmentedBar segments={progress.segments} />
		</div>
	);
}

const jumpClass =
	"rounded-control text-accent-strong hover:underline focus-visible:outline-2 focus-visible:outline-focus max-md:min-h-11";

/**
 * How far the thread's topics are: the counts line is the content, the bar below it is decoration. Each row is a column
 * (#689): the tag on its own line (so it never wraps beside a long title), the title, then who has it or who it waits
 * on and the jump, a line left out when it has nothing.
 */
function ProgressBody({
	viewModel,
	onJump,
}: {
	viewModel: ThreadOverviewViewModel;
	onJump: (messageId: string) => void;
}) {
	const { progress } = viewModel.progress;
	if (!progress) {
		return null;
	}
	return (
		<div className="flex flex-col gap-2 text-sm">
			<p>{progress.line}</p>
			<SegmentedBar segments={progress.segments} />
			<ul className="mt-1 flex flex-col gap-2">
				{progress.rows.map((row) => (
					<li key={row.key} data-bucket={row.bucket.label} className="flex flex-col gap-1">
						<Badge tone={row.bucket.tone} className="self-start" data-item="tag">
							{row.bucket.label}
						</Badge>
						<span data-item="title" className="min-w-0 break-words">
							{row.title}
						</span>
						{(row.who || row.waiting || row.messageId !== null) && (
							<span className="flex flex-wrap items-center gap-x-2 text-ink-muted text-xs">
								{row.who && <span>{row.who}</span>}
								{row.waiting && <span data-item="waiting">{row.waiting}</span>}
								{row.messageId !== null && (
									<button
										type="button"
										className={jumpClass}
										onClick={() => onJump(row.messageId ?? "")}
									>
										{translate("overview.progress.jump")}
									</button>
								)}
							</span>
						)}
					</li>
				))}
			</ul>
		</div>
	);
}

function ReferencesBody({ viewModel }: { viewModel: ThreadOverviewViewModel }) {
	const { rows, note, threadId } = viewModel.references;
	return <ReferencesBodyView threadId={threadId} rows={rows} empty={null} note={note} />;
}
