import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { Icon } from "@/shared/ui/icon";
import { List, ListRow } from "@/shared/ui/list";
import type { ScheduledListViewModel, ScheduledRowHandlers } from "../types/scheduled-list.types";

/**
 * The Scheduled list's body in each of its states (#309): loading, failed (with a retry), empty (what lands here and
 * how to put something here), or the rows soonest first, each with where it goes, its first line, when it goes out and
 * what can be done with it. A message the hub could not post says why in plain words, and can only be cancelled. Pure over its view model, so the workshop draws every state with sample data.
 */
export function ScheduledRowsView({
	list,
	handlers,
	onRetry,
}: {
	list: ScheduledListViewModel;
	handlers: ScheduledRowHandlers;
	onRetry: () => void;
}) {
	if (list.state === "loading") {
		return <p className="text-ink-muted">{translate("scheduled.loading")}</p>;
	}
	if (list.state === "failed") {
		return (
			<div className="flex items-center gap-3">
				<p role="alert" className="text-danger">
					{translate("scheduled.failed")}
				</p>
				<Button onClick={onRetry}>{translate("common.retry")}</Button>
			</div>
		);
	}
	if (list.state === "empty") {
		return (
			<div className="flex flex-col gap-1 rounded-panel border border-line border-dashed p-6">
				<p className="font-medium">{translate("scheduled.empty")}</p>
				<p className="text-ink-muted text-sm">{translate("scheduled.empty.hint")}</p>
			</div>
		);
	}
	return (
		<List aria-label={translate("scheduled.title")}>
			{list.rows.map((row) => (
				<ListRow
					key={row.id}
					selected={row.id === list.selectedId}
					onSelect={() => handlers.onSelect(row.id)}
					className="px-3 py-3"
				>
					<div className="flex flex-col gap-2" data-state={row.state}>
						<header className="flex flex-wrap items-baseline gap-x-2 text-sm">
							<span className="font-medium">{row.where}</span>
							<span className="min-w-0 truncate text-ink-muted">{row.thread}</span>
							<time dateTime={row.datetime} className="ml-auto text-ink-muted text-xs">
								{row.state === "failed"
									? translate("scheduled.row.wasFor", { when: row.when })
									: translate("scheduled.row.when", { when: row.when, relative: row.relative })}
							</time>
						</header>
						{row.state === "failed" && (
							<p className="flex items-start gap-2 text-danger text-sm">
								<Icon name="blocked" />
								<span>
									<strong className="font-medium">{translate("scheduled.row.notSent")}</strong>{" "}
									{row.failure}
								</span>
							</p>
						)}
						<p className="text-sm">{row.snippet}</p>
						<footer className="flex flex-wrap gap-2">
							{row.state !== "failed" && (
								<>
									<Button onClick={() => handlers.onEdit(row.id)}>
										{translate("scheduled.edit")}
									</Button>
									<Button onClick={() => handlers.onReschedule(row.id)}>
										{translate("scheduled.reschedule")}
									</Button>
									<Button onClick={() => handlers.onSendNow(row.id)}>
										{translate("scheduled.sendNow")}
									</Button>
								</>
							)}
							<Button variant="ghost" onClick={() => handlers.onCancel(row.id)}>
								{translate(row.state === "failed" ? "scheduled.cancelFailed" : "scheduled.cancel")}
							</Button>
						</footer>
					</div>
				</ListRow>
			))}
		</List>
	);
}
