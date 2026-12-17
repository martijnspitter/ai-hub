import { translate } from "@/core/i18n/translate";
import type { CheckViewModel } from "../types/machines.types";
import { CommandView } from "./command.view";
import { FactView } from "./fact.view";

/** A machine's setup checks, each ✓ or ✗ with what was found and, for a ✗, the command that fixes it. */
export function MachineChecksView({ checks }: { checks: readonly CheckViewModel[] }) {
	return (
		<ul aria-label={translate("machines.checks")} className="flex flex-col gap-3">
			{checks.map((check) => (
				<FactView key={check.key} fact={check}>
					{check.detail && <p className="pl-6 text-ink-muted text-sm">{check.detail}</p>}
					{check.fix && (
						<div className="pl-6">
							<CommandView label={translate("machines.fix")} command={check.fix} />
						</div>
					)}
				</FactView>
			))}
		</ul>
	);
}
