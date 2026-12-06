import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { referenceFromUrl } from "@/shared/lib/references";
import { Avatar } from "@/shared/ui/avatar";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { ReferenceLink } from "@/shared/ui/reference-link";
import { SidePanelSection } from "@/shared/ui/side-panel";
import { Tabs } from "@/shared/ui/tabs";
import type {
	OverviewSectionId,
	SectionViewModel,
	ThreadOverviewViewModel,
} from "../types/overview.types";

export interface OverviewHandlers {
	readonly onToggleFold: (foldKey: string) => void;
	readonly onShowMore: () => void;
	readonly onRetry: () => void;
	readonly onJump: (messageId: string) => void;
	readonly onAddSomeone: () => void;
}

// On a phone every control is at least 44px tall (docs/design/04 §10a).
const linkClass =
	"truncate text-accent-strong hover:underline max-md:inline-flex max-md:min-h-11 max-md:items-center";
const emptyClass = "text-ink-muted text-sm";

/**
 * The thread panel's sections, as the thread overview says them (#390): beside the thread each is a section that
 * folds; on a phone (`segments`) they are the sheet's segments. Summary (#302) and Progress (#278) come before these,
 * and show nothing until they exist. Everything it shows comes in the viewModel; a read that has nothing yet says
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
	if (viewModel.status === "loading") {
		return (
			<p role="status" className={emptyClass}>
				{translate("overview.loading")}
			</p>
		);
	}
	if (viewModel.status === "failed") {
		return (
			<div role="alert" className="flex flex-col items-start gap-2 text-sm">
				<p className="text-ink-muted">{translate("overview.failed")}</p>
				<Button variant="secondary" onClick={handlers.onRetry}>
					{translate("common.retry")}
				</Button>
			</div>
		);
	}
	const sections: ReadonlyArray<{ id: OverviewSectionId; body: ReactNode }> = [
		{ id: "agents", body: <AgentsBody viewModel={viewModel} /> },
		{ id: "waiting", body: <WaitingBody viewModel={viewModel} /> },
		{ id: "references", body: <ReferencesBody viewModel={viewModel} /> },
		{
			id: "participants",
			body: <ParticipantsBody viewModel={viewModel} onAddSomeone={handlers.onAddSomeone} />,
		},
		{ id: "activity", body: <ActivityBody viewModel={viewModel} handlers={handlers} /> },
	];
	if (layout === "segments") {
		return (
			<Tabs
				aria-label={translate("overview.segments")}
				tabs={sections.map(({ id, body }) => ({
					value: id,
					label: translate(`overview.segment.${id}`),
					content: <div className="flex flex-col gap-2">{body}</div>,
				}))}
			/>
		);
	}
	return (
		<>
			{sections.map(({ id, body }) => {
				const section: SectionViewModel = viewModel[id];
				return (
					<SidePanelSection
						key={id}
						title={section.title}
						data-section={id}
						fold={{
							folded: section.folded,
							foldLabel: translate("overview.fold", { title: section.title }),
							onToggle: () => handlers.onToggleFold(section.foldKey),
						}}
					>
						{body}
					</SidePanelSection>
				);
			})}
		</>
	);
}

function AgentsBody({ viewModel }: { viewModel: ThreadOverviewViewModel }) {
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
