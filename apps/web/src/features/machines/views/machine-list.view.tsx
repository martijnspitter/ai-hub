import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import type { MachineListStatus, MachineRowViewModel } from "../types/machines.types";
import { type MachineRowHandlers, MachineRowView } from "./machine-row.view";

export interface MachineListHandlers extends MachineRowHandlers {
	readonly onRetry: () => void;
}

/**
 * Your machines, as rows: loading, failed with a retry, or the rows. With none, `empty` says how to connect one: the
 * caller passes it, as what it says (the commands) comes from the hub.
 */
export function MachineListView({
	status,
	machines,
	keepAwakePending,
	handlers,
	empty,
}: {
	status: MachineListStatus;
	machines: readonly MachineRowViewModel[];
	keepAwakePending: boolean;
	handlers: MachineListHandlers;
	empty: ReactNode;
}) {
	return (
		<>
			{status === "loading" && (
				<p className="text-ink-muted" role="status">
					{translate("machines.loading")}
				</p>
			)}
			{status === "failed" && (
				<div className="flex items-center gap-3">
					<p className="text-danger">{translate("machines.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{status === "ready" && machines.length === 0 && empty}
			<ul aria-label={translate("machines.list")} className="flex flex-col gap-2">
				{machines.map((machine) => (
					<MachineRowView
						key={machine.id}
						machine={machine}
						keepAwakePending={keepAwakePending}
						handlers={handlers}
					/>
				))}
			</ul>
		</>
	);
}
