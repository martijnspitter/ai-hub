import { formatDateTime } from "@/core/i18n/format";
import type { TranslationKey } from "@/core/i18n/translate";
import { translate } from "@/core/i18n/translate";
import type {
	CheckViewModel,
	FactViewModel,
	MachineCheck,
	MachinePresence,
	MachineRowViewModel,
	MachineSource,
	MachineTone,
} from "../types/machines.types";

function srLabel(label: string, ok: boolean): string {
	return translate("machines.sr", {
		label,
		status: translate(ok ? "machines.passing" : "machines.failing"),
	});
}

/** A ✓ or ✗ with its words, and the same said to screen readers. */
export function factViewModel(key: string, label: string, ok: boolean): FactViewModel {
	return { key, label, ok, srLabel: srLabel(label, ok) };
}

// The checks' keys are the daemon's (an open set): one this app doesn't know shows as it is.
const checkLabels: Readonly<Record<string, TranslationKey>> = {
	versions: "machines.check.versions",
	harness: "machines.check.harness",
	skill: "machines.check.skill",
	daemon: "machines.check.daemon",
};

/** One check as a line: the fix only while it fails. */
export function checkViewModel(check: MachineCheck): CheckViewModel {
	const label = checkLabels[check.key];
	return {
		...factViewModel(check.key, label ? translate(label) : check.key, check.ok),
		detail: check.detail,
		fix: check.ok ? null : check.fix,
	};
}

const presenceTones: Record<MachinePresence, MachineTone> = {
	working: "accent",
	idle: "success",
	offline: "neutral",
};

/** A machine's row: its presence, harnesses, sandbox, repos, and what the hub says of its version and setup. */
function machineRowViewModel(machine: MachineSource): MachineRowViewModel {
	return {
		id: machine.id,
		name: machine.name,
		presence: translate(`machines.presence.${machine.presence}`),
		tone: presenceTones[machine.presence],
		since: translate("machines.since", { time: formatDateTime(machine.presenceChangedAt) }),
		harnesses:
			machine.harnesses.length > 0
				? machine.harnesses.join(translate("chat.separator"))
				: translate("machines.none"),
		isolation:
			machine.isolation.name === "none"
				? translate("machines.isolation.none")
				: translate("machines.isolation", {
						name: machine.isolation.name,
						version: machine.isolation.version,
					}).trim(),
		repos: machine.repos,
		version: machine.version ? translate("machines.version", { version: machine.version }) : null,
		checks: (machine.checks ?? []).map(checkViewModel),
		keepAwake: machine.keepAwake,
		keepingAwake: machine.keepingAwake,
	};
}

/** Your machines, working ones first, then idle, then offline; by name within each. */
export function machineRowsViewModel(machines: readonly MachineSource[]): MachineRowViewModel[] {
	const rank: Record<MachinePresence, number> = { working: 0, idle: 1, offline: 2 };
	return [...machines]
		.sort((a, b) => rank[a.presence] - rank[b.presence] || a.name.localeCompare(b.name))
		.map(machineRowViewModel);
}
