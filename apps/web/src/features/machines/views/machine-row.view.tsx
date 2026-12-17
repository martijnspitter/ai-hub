import { translate } from "@/core/i18n/translate";
import { Badge } from "@/shared/ui/badge";
import { Switch } from "@/shared/ui/switch";
import type { MachineRowViewModel } from "../types/machines.types";
import { FactView } from "./fact.view";
import { MachineChecksView } from "./machine-checks.view";

export interface MachineRowHandlers {
	readonly onKeepAwake: (machineId: string, keepAwake: boolean) => void;
}

/**
 * One machine your agent runs on: whether it is online and since when, its harnesses, sandbox and repos, the `hub`
 * version, the setup checks each ✓ or ✗ with its fix, and the keep-awake switch. /agent and Settings draw this one row.
 */
export function MachineRowView({
	machine,
	keepAwakePending,
	handlers,
}: {
	machine: MachineRowViewModel;
	keepAwakePending: boolean;
	handlers: MachineRowHandlers;
}) {
	return (
		<li
			data-machine={machine.id}
			className="flex flex-col gap-1 rounded-panel border border-line bg-surface p-3"
		>
			<div className="flex flex-wrap items-center gap-2">
				<span className="font-medium">{machine.name}</span>
				<Badge tone={machine.tone}>{machine.presence}</Badge>
				<span className="text-ink-muted text-xs">{machine.seen}</span>
				{machine.keepingAwake && <Badge tone="accent">{translate("machines.keepingAwake")}</Badge>}
			</div>
			<div className="flex flex-wrap items-center gap-1.5 text-ink-muted text-sm">
				<span>{machine.harnesses}</span>
				<Badge>{machine.isolation}</Badge>
				{machine.repos.map((repo) => (
					<Badge key={repo}>{repo}</Badge>
				))}
			</div>
			{(machine.version || machine.allPass) && (
				<div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
					{machine.version && (
						<p className="text-ink-muted" data-machine-version="">
							{machine.version}
						</p>
					)}
					{machine.allPass && (
						<ul aria-label={translate("machines.checks")}>
							<FactView fact={machine.allPass} />
						</ul>
					)}
				</div>
			)}
			{machine.checks.length > 0 && (
				<div className="py-1.5">
					<MachineChecksView checks={machine.checks} />
				</div>
			)}
			<label className="flex items-start gap-2 text-sm">
				<Switch
					checked={machine.keepAwake}
					disabled={keepAwakePending}
					onCheckedChange={(on) => handlers.onKeepAwake(machine.id, on)}
					aria-label={translate("machines.keepAwake")}
				/>
				<span className="flex flex-col">
					<span>{translate("machines.keepAwake")}</span>
					<span className="text-ink-muted text-xs">{translate("machines.keepAwakeHelp")}</span>
				</span>
			</label>
		</li>
	);
}
