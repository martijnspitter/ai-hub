import { translate } from "@/core/i18n/translate";
import { ThreadSessionView } from "@/features/agent";
import { referenceFromUrl } from "@/shared/lib/references";
import { Badge } from "@/shared/ui/badge";
import { CommandLink } from "@/shared/ui/command-link";
import { Dialog } from "@/shared/ui/dialog";
import { ReferenceLink } from "@/shared/ui/reference-link";
import { SidePanel, SidePanelSection } from "@/shared/ui/side-panel";
import type { ThreadPanelViewModel } from "../types/thread.types";
import { AuthorView } from "./author.view";

/**
 * Quiet's details panel beside an open thread: participants, your agent's session, the pull requests and issues it
 * links to, and the session log. Read-only: everything it shows is reachable from the thread too. Shown from `xl` up;
 * below that `?panel=thread` (`]`, the Details link) shows it as a sheet.
 */
export function ThreadSidePanelView({
	threadId,
	panel,
	open,
	closeHref,
	narrow,
	onDismiss,
}: {
	threadId: string;
	panel: ThreadPanelViewModel;
	/** `?panel=thread`: below `xl` the panel is then shown as a sheet. */
	open: boolean;
	/** Where the sheet's close link goes (the thread without `?panel=`). */
	closeHref: string;
	/** Below 768px the panel is a bottom sheet (scrim, ✕, drag down), not a side panel. */
	narrow: boolean;
	onDismiss: (path: string) => void;
}) {
	if (narrow) {
		return (
			<Dialog
				placement="sheet"
				open={open}
				onOpenChange={(next) => {
					if (!next) {
						onDismiss(closeHref);
					}
				}}
				title={translate("panel.title")}
				closeLabel={translate("panel.close")}
			>
				<div className="flex min-h-0 flex-1 flex-col gap-5 overflow-y-auto px-4 pb-6">
					<PanelSections threadId={threadId} panel={panel} />
				</div>
			</Dialog>
		);
	}
	return (
		<SidePanel
			aria-label={translate("panel.title")}
			sheet
			className={open ? undefined : "max-xl:hidden"}
		>
			{open && (
				<CommandLink
					href={closeHref}
					className="self-end rounded-control px-2 py-1 text-ink-muted text-sm hover:bg-hover hover:text-ink xl:hidden"
				>
					{translate("panel.close")}
				</CommandLink>
			)}
			<PanelSections threadId={threadId} panel={panel} />
		</SidePanel>
	);
}

function PanelSections({ threadId, panel }: { threadId: string; panel: ThreadPanelViewModel }) {
	return (
		<>
			<SidePanelSection title={translate("panel.participants")}>
				<ul className="flex flex-col gap-1.5">
					{panel.participants.map((participant) => (
						<li
							key={participant.key}
							data-unit={participant.author.unit}
							className="flex items-center gap-2 text-sm"
						>
							<AuthorView author={participant.author} />
						</li>
					))}
				</ul>
			</SidePanelSection>
			<SidePanelSection title={translate("panel.session")}>
				<ThreadSessionView threadId={threadId} />
			</SidePanelSection>
			<SidePanelSection title={translate("panel.linked")}>
				{panel.linked.length === 0 && (
					<p className="text-ink-muted text-sm">{translate("panel.linked.none")}</p>
				)}
				<ul className="flex flex-col gap-1.5">
					{panel.linked.map((item) => (
						<li key={item.key} className="flex flex-col text-sm">
							<span className="flex items-center gap-2">
								<LinkedItemLink url={item.url} title={item.title} />
								{item.state && <Badge tone={item.state.tone}>{item.state.label}</Badge>}
							</span>
							<span className="text-ink-muted text-xs">
								{item.kind}
								{item.where && ` · ${item.where}`}
							</span>
						</li>
					))}
				</ul>
			</SidePanelSection>
			<SidePanelSection title={translate("panel.log")}>
				{panel.log.length === 0 && (
					<p className="text-ink-muted text-sm">{translate("panel.log.none")}</p>
				)}
				<ol className="flex flex-col gap-1.5">
					{panel.log.map((entry) => (
						<li key={entry.key} className="flex items-center gap-2 text-xs">
							<Badge tone={entry.tone}>{entry.state}</Badge>
							<span className="truncate">{entry.title}</span>
							<time className="ml-auto shrink-0 text-ink-muted">{entry.time}</time>
						</li>
					))}
				</ol>
			</SidePanelSection>
		</>
	);
}

const linkClass = "truncate text-accent-strong hover:underline";

/** A linked item: through the app's link action when it is a pull request, issue or commit, else a plain link. */
function LinkedItemLink({ url, title }: { url: string; title: string }) {
	const reference = referenceFromUrl(url);
	if (reference) {
		return <ReferenceLink reference={reference} text={title} className={linkClass} />;
	}
	return (
		<a href={url} target="_blank" rel="noreferrer noopener" className={linkClass}>
			{title}
		</a>
	);
}
