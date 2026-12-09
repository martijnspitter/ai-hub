import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { ActedNoteView } from "@/features/agent";
import { cx } from "@/shared/lib/cx";
import { paths } from "@/shared/lib/paths";
import { referenceFromUrl } from "@/shared/lib/references";
import { Avatar } from "@/shared/ui/avatar";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { FoldStack } from "@/shared/ui/fold-stack";
import { Icon } from "@/shared/ui/icon";
import { IconButton } from "@/shared/ui/icon-button";
import { ReferenceLink } from "@/shared/ui/reference-link";
import { SegmentedBar } from "@/shared/ui/segmented-bar";
import { Tabs } from "@/shared/ui/tabs";
import type {
	OverviewSectionId,
	SectionViewModel,
	SummaryViewModel,
	ThreadOverviewViewModel,
} from "../types/overview.types";

export interface OverviewHandlers {
	readonly onToggleFold: (foldKey: string) => void;
	readonly onShowMore: () => void;
	readonly onCopyTail: (sessionId: string, runnerName: string) => void;
	readonly onRetry: () => void;
	readonly onJump: (messageId: string) => void;
	readonly onAddSomeone: () => void;
	readonly onHide?: (() => void) | undefined;
}

// On a phone every control is at least 44px tall (docs/design/04 §10a).
const linkClass =
	"truncate text-accent-strong hover:underline max-md:inline-flex max-md:min-h-11 max-md:items-center";
const emptyClass = "text-ink-muted text-sm";

/**
 * The thread panel's sections, as the thread overview says them (#390): beside the thread each is a section that
 * folds; on a phone (`segments`) they are the sheet's segments. The Summary (#549) is fixed above them; the sections fold and scroll inside. Everything it shows comes in the viewModel; a read that has nothing yet says
 * so, and a failed one says that and offers to try again.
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
	const sections: ReadonlyArray<{ id: OverviewSectionId; body: ReactNode }> = [
		{ id: "progress", body: <ProgressBody viewModel={viewModel} onJump={handlers.onJump} /> },
		{ id: "decisions", body: <DecisionsBody viewModel={viewModel} onJump={handlers.onJump} /> },
		{ id: "agents", body: <AgentsBody viewModel={viewModel} onCopyTail={handlers.onCopyTail} /> },
		{ id: "waiting", body: <WaitingBody viewModel={viewModel} /> },
		{ id: "references", body: <ReferencesBody viewModel={viewModel} /> },
		{
			id: "participants",
			body: <ParticipantsBody viewModel={viewModel} onAddSomeone={handlers.onAddSomeone} />,
		},
		{ id: "activity", body: <ActivityBody viewModel={viewModel} handlers={handlers} /> },
	];
	const head = <SummaryHead summary={viewModel.summary} hide={hide} />;
	if (layout === "segments") {
		return (
			<div className="flex min-h-0 flex-1 flex-col">
				<div className="flex-none pb-3">{head}</div>
				<Tabs
					aria-label={translate("overview.segments")}
					className="flex min-h-0 flex-1 flex-col"
					panelClassName="min-h-0 flex-1 overflow-y-auto"
					tabs={sections.map(({ id, body }) => ({
						value: id,
						label: translate(`overview.segment.${id}`),
						content: <div className="flex flex-col gap-2 pb-6">{body}</div>,
					}))}
				/>
			</div>
		);
	}
	return (
		<FoldStack
			head={head}
			sections={sections.map(({ id, body }) => {
				const section: SectionViewModel = viewModel[id];
				return {
					id,
					title: section.title,
					folded: section.folded,
					foldLabel: translate("overview.fold", { title: section.title }),
					onToggle: () => handlers.onToggleFold(section.foldKey),
					foldedSummary: id === "progress" ? <ProgressGlance viewModel={viewModel} /> : undefined,
					body,
				};
			})}
		/>
	);
}

/** The Summary (#549): fixed above the sections, the same four items always; an item with no value says what is missing. */
function SummaryHead({ summary, hide }: { summary: SummaryViewModel; hide: ReactNode }) {
	const { title, status, agents, goal } = summary;
	return (
		<section
			aria-label={translate("overview.summary")}
			data-section="summary"
			data-status={status.id}
			className="flex flex-col gap-2 text-sm"
		>
			<div className="flex items-start gap-2">
				<p
					data-item="title"
					className={cx(
						"min-w-0 flex-1 break-words font-semibold",
						!title.text && "text-ink-muted",
					)}
				>
					{title.text ?? title.empty}
				</p>
				<Badge tone={status.tone} className="flex-none" data-item="status">
					<Icon name={status.icon} className="size-3" />
					{status.label}
				</Badge>
				{hide}
			</div>
			<p data-item="agents" className={cx("text-xs", agents.text ? "text-ink" : "text-ink-muted")}>
				{agents.text ?? agents.empty}
			</p>
			<p
				data-item="goal"
				className={cx("line-clamp-2 break-words", !goal.text && "text-ink-muted text-xs")}
			>
				{goal.text ?? goal.empty}
			</p>
		</section>
	);
}

/** Progress folded: its counts and bar stay in the header, the glance the section is for. */
function ProgressGlance({ viewModel }: { viewModel: ThreadOverviewViewModel }) {
	const { progress } = viewModel.progress;
	if (!progress) {
		return null;
	}
	return (
		<span data-glance="progress" className="flex min-w-0 flex-1 flex-col gap-1 pr-1 font-normal">
			<span className="truncate">{progress.line}</span>
			<SegmentedBar segments={progress.segments} />
		</span>
	);
}

const jumpClass =
	"rounded-control text-accent-strong hover:underline focus-visible:outline-2 focus-visible:outline-focus max-md:min-h-11";

/** What the Overview says was decided, what is still open and the steps (owners as the author wrote them). */
function DecisionsBody({
	viewModel,
	onJump,
}: {
	viewModel: ThreadOverviewViewModel;
	onJump: (messageId: string) => void;
}) {
	const { card, empty } = viewModel.decisions;
	if (!card) {
		return <p className={emptyClass}>{empty}</p>;
	}
	return (
		<div className="flex flex-col gap-3 text-sm">
			{card.updated && <span className="text-ink-muted text-xs">{card.updated}</span>}
			{card.decisions.length > 0 && (
				<div className="flex flex-col gap-1">
					<h4 className="text-ink-muted text-xs">{translate("overview.summary.decisions")}</h4>
					<ul className="flex flex-col gap-1.5">
						{card.decisions.map((d) => (
							<li key={d.key} className="flex flex-col">
								<span className="min-w-0 break-words">{d.text}</span>
								{d.messageId !== null && (
									<button
										type="button"
										className={`${jumpClass} self-start text-xs`}
										onClick={() => onJump(d.messageId ?? "")}
									>
										{translate("overview.summary.jumpDecision")}
									</button>
								)}
							</li>
						))}
					</ul>
				</div>
			)}
			{card.openPoints.length > 0 && (
				<div className="flex flex-col gap-1">
					<h4 className="text-ink-muted text-xs">{translate("overview.summary.openPoints")}</h4>
					<ul className="flex flex-col gap-1.5">
						{card.openPoints.map((p) => (
							<li key={p.key} className="flex flex-col gap-0.5">
								<span className="flex items-start gap-2">
									<Badge tone={p.state.tone}>{p.state.label}</Badge>
									<span className="min-w-0 break-words">{p.text}</span>
								</span>
								{p.owner && <span className="text-ink-muted text-xs">{p.owner}</span>}
							</li>
						))}
					</ul>
				</div>
			)}
			{card.steps.length > 0 && (
				<div className="flex flex-col gap-1">
					<h4 className="text-ink-muted text-xs">{translate("overview.summary.steps")}</h4>
					<ul className="flex flex-col gap-1.5">
						{card.steps.map((st) => (
							<li key={st.key} className="flex items-start gap-2">
								<Badge tone={st.state.tone}>{st.state.label}</Badge>
								<span className="min-w-0 break-words">{st.title}</span>
							</li>
						))}
					</ul>
				</div>
			)}
		</div>
	);
}

/** How far the thread's topics are: the counts line is the content, the bar below it is decoration. */
function ProgressBody({
	viewModel,
	onJump,
}: {
	viewModel: ThreadOverviewViewModel;
	onJump: (messageId: string) => void;
}) {
	const { progress, empty } = viewModel.progress;
	if (!progress) {
		return <p className={emptyClass}>{empty}</p>;
	}
	return (
		<div className="flex flex-col gap-2 text-sm">
			<p>{progress.line}</p>
			<SegmentedBar segments={progress.segments} />
			<ul className="mt-1 flex flex-col gap-2">
				{progress.rows.map((row) => (
					<li key={row.key} data-bucket={row.bucket.label} className="flex flex-col gap-0.5">
						<span className="flex items-start gap-2">
							<Badge tone={row.bucket.tone}>{row.bucket.label}</Badge>
							<span className="min-w-0 break-words">{row.title}</span>
						</span>
						<span className="flex flex-wrap items-center gap-x-2 text-ink-muted text-xs">
							<span>{row.kindLabel}</span>
							{row.who && <span>{row.who}</span>}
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
					</li>
				))}
			</ul>
		</div>
	);
}

function AgentsBody({
	viewModel,
	onCopyTail,
}: {
	viewModel: ThreadOverviewViewModel;
	onCopyTail: (sessionId: string, runnerName: string) => void;
}) {
	const { rows, empty } = viewModel.agents;
	if (empty) {
		return <p className={emptyClass}>{empty}</p>;
	}
	return (
		<ul aria-live="polite" className="flex flex-col gap-1.5">
			{rows.map((row) => (
				<li
					key={row.id}
					data-state={row.kind}
					className={`flex flex-wrap items-center gap-x-2 text-sm ${row.kind === "failed" ? "text-danger" : ""}`}
				>
					<span
						aria-hidden="true"
						className={`size-2 shrink-0 rounded-full ${row.kind === "failed" ? "bg-danger" : row.kind === "stalled" ? "bg-warning" : "bg-accent"}`}
					/>
					<span>{row.text}</span>
					{row.queued && <span className="text-ink-muted">{row.queued}</span>}
					{row.note && <span className="text-ink-muted text-xs">{row.note}</span>}
					<ActedNoteView note={row.copyTail?.actedNote} />
					{row.copyTail && (
						<Button
							variant="ghost"
							className="px-2 py-0.5 text-xs"
							onClick={() =>
								row.copyTail && onCopyTail(row.copyTail.sessionId, row.copyTail.runnerName ?? "")
							}
						>
							{translate("session.tail.copy")}
						</Button>
					)}
				</li>
			))}
		</ul>
	);
}

function WaitingBody({ viewModel }: { viewModel: ThreadOverviewViewModel }) {
	const { rows, empty } = viewModel.waiting;
	if (empty) {
		return <p className={emptyClass}>{empty}</p>;
	}
	return (
		<ul className="flex flex-col gap-2">
			{rows.map((row) => (
				<li key={row.id} data-kind={row.kindLabel} className="flex flex-col gap-0.5 text-sm">
					<span className="flex items-start gap-2">
						<Badge tone="neutral">{row.kindLabel}</Badge>
						<span className="min-w-0 break-words">{row.title}</span>
					</span>
					<span className="text-ink-muted text-xs">{row.meta}</span>
				</li>
			))}
		</ul>
	);
}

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

function ReferencesBody({ viewModel }: { viewModel: ThreadOverviewViewModel }) {
	const { rows, empty } = viewModel.references;
	if (empty) {
		return <p className={emptyClass}>{empty}</p>;
	}
	return (
		<ul className="flex flex-col gap-2">
			{rows.map((row) => (
				<li key={row.key} className="flex flex-col text-sm">
					<span className="flex items-center gap-2">
						<ReferenceItemLink url={row.url} text={row.label} />
						<Badge tone={row.state.tone}>{row.state.label}</Badge>
					</span>
					<span className="text-ink-muted text-xs">
						{row.kindLabel}
						{row.title && ` · ${row.title}`}
					</span>
				</li>
			))}
		</ul>
	);
}

function ParticipantsBody({
	viewModel,
	onAddSomeone,
}: {
	viewModel: ThreadOverviewViewModel;
	onAddSomeone: () => void;
}) {
	const { rows, empty } = viewModel.participants;
	return (
		<>
			{empty ? (
				<p className={emptyClass}>{empty}</p>
			) : (
				<ul className="flex flex-col gap-1.5">
					{rows.map((row) => (
						<li key={row.key} data-unit={row.unit} className="flex items-center gap-2 text-sm">
							<Avatar shape={row.shape} initials={row.initials} />
							<span className="font-medium" title={row.handle}>
								{row.agentId ? (
									<CommandLink
										href={paths.agentProfile(row.agentId)}
										className="hover:underline max-md:inline-flex max-md:min-h-11 max-md:items-center"
									>
										{row.name}
									</CommandLink>
								) : (
									row.name
								)}
							</span>
							{!row.isAgent && <span className="text-ink-muted">{row.handle}</span>}
							{row.isAgent && <Badge tone="accent">{translate("message.agent")}</Badge>}
						</li>
					))}
				</ul>
			)}
			<Button
				variant="ghost"
				className="-ml-2 self-start"
				disabled={!viewModel.canAddSomeone}
				onClick={onAddSomeone}
			>
				{translate("overview.participants.add")}
			</Button>
		</>
	);
}

function ActivityBody({
	viewModel,
	handlers,
}: {
	viewModel: ThreadOverviewViewModel;
	handlers: OverviewHandlers;
}) {
	const { rows, empty, showMore } = viewModel.activity;
	if (empty) {
		return <p className={emptyClass}>{empty}</p>;
	}
	return (
		<>
			<ol className="flex flex-col gap-2">
				{rows.map((row) => (
					<li key={row.key} className="flex flex-col text-sm">
						<span className="min-w-0 break-words">{row.text}</span>
						<span className="flex items-center gap-2 text-ink-muted text-xs">
							<time>{row.time}</time>
							{row.messageId !== null && (
								<button
									type="button"
									className="rounded-control text-accent-strong hover:underline focus-visible:outline-2 focus-visible:outline-focus max-md:min-h-11"
									onClick={() => handlers.onJump(row.messageId ?? "")}
								>
									{translate("overview.activity.jump")}
								</button>
							)}
						</span>
					</li>
				))}
			</ol>
			{showMore && (
				<Button variant="ghost" className="-ml-2 self-start" onClick={handlers.onShowMore}>
					{showMore}
				</Button>
			)}
		</>
	);
}
