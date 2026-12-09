import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { CommandLink } from "@/shared/ui/command-link";
import { Dialog } from "@/shared/ui/dialog";
import { SidePanel } from "@/shared/ui/side-panel";
import { ThreadOverviewView } from "./thread-overview.view";

/**
 * Quiet's details panel beside an open thread: where the thread stands (#390), the sections of
 * `features/thread-overview`: the Summary (the newest status card, #302), agents at work, what it waits on, pull requests
 * and issues, participants and activity. Everything it shows is reachable from the thread
 * too. Shown from `xl` up; below that `?panel=overview` (`]`, the Overview link) shows it as a sheet, and on a phone as a
 * bottom sheet whose sections are segments.
 */
export function ThreadSidePanelView({
	threadId,
	title,
	threadPath,
	myMessageIds,
	open,
	hiddenWide,
	closeHref,
	narrow,
	onDismiss,
}: {
	threadId: string;
	/** The thread's title, for the Summary. */
	title: string;
	/** The thread's own path, for jumping to one of its messages. */
	threadPath: string;
	/** Ids of the messages I posted in it. */
	myMessageIds: ReadonlySet<string>;
	/** `?panel=overview`: below `xl` the panel is then shown as a sheet. */
	open: boolean;
	/** The person hid the panel beside the thread (from `xl`); an explicit `?panel=overview` still shows it. */
	hiddenWide: boolean;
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
				title={translate("overview.title")}
				closeLabel={translate("overview.close")}
			>
				<div className="flex min-h-0 flex-1 flex-col px-4">
					<ThreadOverviewView
						layout="segments"
						threadId={threadId}
						title={title}
						threadPath={threadPath}
						myMessageIds={myMessageIds}
						dismissPath={closeHref}
					/>
				</div>
			</Dialog>
		);
	}
	return (
		<SidePanel
			aria-label={translate("overview.title")}
			sheet
			contained
			className={cx(!open && "max-xl:hidden", hiddenWide && !open && "xl:hidden")}
		>
			{open && (
				<CommandLink
					href={closeHref}
					className="self-end rounded-control px-2 py-1 text-ink-muted text-sm hover:bg-hover hover:text-ink xl:hidden"
				>
					{translate("overview.close")}
				</CommandLink>
			)}
			<ThreadOverviewView
				layout="sections"
				threadId={threadId}
				title={title}
				threadPath={threadPath}
				myMessageIds={myMessageIds}
				dismissPath={open ? closeHref : null}
			/>
		</SidePanel>
	);
}
