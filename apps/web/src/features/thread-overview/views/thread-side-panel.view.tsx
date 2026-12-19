import { translate } from "@/core/i18n/translate";
import { PullRequestDiffHostView } from "@/features/pull-request-diffs";
import { cx } from "@/shared/lib/cx";
import { Dialog } from "@/shared/ui/dialog";
import { SidePanel } from "@/shared/ui/side-panel";
import { ThreadOverviewView } from "./thread-overview.view";

/**
 * Quiet's details panel beside an open thread: where the thread stands (#390), the head (status, agents and waiting-on-you tags, people, goal) and the sections Progress and Links (#652). Shown from `xl` up; below that `?panel=overview` (`]`) shows it as a sheet, and on a phone as a bottom sheet of
 * segments. Hiding it is its own button (#605).
 */
export function ThreadSidePanelView({
	threadId,
	threadPath,
	myUserId,
	myMessageIds,
	open,
	hiddenWide,
	closeHref,
	narrow,
	onDismiss,
	onHide,
}: {
	threadId: string;
	/** The thread's own path, for jumping to one of its messages. */
	threadPath: string;
	/** Who I am: what waits on me is tagged. */
	myUserId: string | null;
	/** Ids of the messages I posted in it. */
	myMessageIds: ReadonlySet<string>;
	/** `?panel=overview`: below `xl` the panel is then shown as a sheet. */
	open: boolean;
	/** The person hid the panel beside the thread (from `xl`); an explicit `?panel=overview` still shows it. */
	hiddenWide: boolean;
	/** Where the sheet's close link goes (the thread without `?panel=`). */
	closeHref: string;
	/** Below 768px: a bottom sheet (scrim, ✕, drag down). */
	narrow: boolean;
	onDismiss: (path: string) => void;
	onHide: () => void;
}) {
	return (
		<PullRequestDiffHostView threadId={threadId} threadPath={threadPath}>
			{narrow ? (
				<Dialog
					placement="sheet"
					open={open}
					onOpenChange={(next) => !next && onDismiss(closeHref)}
					title={translate("overview.title")}
					closeLabel={translate("overview.close")}
				>
					<div className="flex min-h-0 flex-1 flex-col px-4">
						<ThreadOverviewView
							layout="segments"
							threadId={threadId}
							myUserId={myUserId}
							threadPath={threadPath}
							myMessageIds={myMessageIds}
							dismissPath={closeHref}
						/>
					</div>
				</Dialog>
			) : (
				<SidePanel
					aria-label={translate("overview.title")}
					sheet
					contained
					className={cx(!open && "max-xl:hidden", hiddenWide && !open && "xl:hidden")}
				>
					<ThreadOverviewView
						layout="sections"
						onHide={onHide}
						threadId={threadId}
						myUserId={myUserId}
						threadPath={threadPath}
						myMessageIds={myMessageIds}
						dismissPath={open ? closeHref : null}
					/>
				</SidePanel>
			)}
		</PullRequestDiffHostView>
	);
}
