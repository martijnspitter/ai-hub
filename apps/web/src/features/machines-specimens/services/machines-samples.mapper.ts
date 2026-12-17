import { translate } from "@/core/i18n/translate";
import {
	type MachineCheck,
	type MachineRowViewModel,
	type MachineSource,
	machineRowsViewModel,
} from "@/features/machines";

// Sample machines for the workshop: what the hub says of a person's computers at each point. Names are neutral
// (adam-laptop, acme).

const base: MachineSource = {
	id: "run_adam_laptop",
	name: "adam-laptop",
	presence: "idle",
	presenceChangedAt: "2026-12-16T09:40:00Z",
	harnesses: ["pi"],
	repos: ["github.com/acme/web-app"],
	isolation: { name: "nono", version: "0.83.0" },
	keepAwake: false,
	keepingAwake: false,
};

const passing: MachineCheck[] = [
	{ key: "versions", ok: true, detail: "hub 0.4.0, the same as this hub", fix: null },
	{ key: "harness", ok: true, detail: "pi 0.9.1 found and starts", fix: null },
	{ key: "skill", ok: true, detail: "hub's instructions for pi are current", fix: null },
	{ key: "daemon", ok: true, detail: "running as a service", fix: null },
];

const online: MachineSource = { ...base, version: "0.4.0", checks: passing, healthy: true };

const offline: MachineSource = {
	...base,
	id: "run_adam_desktop",
	name: "adam-desktop",
	presence: "offline",
	presenceChangedAt: "2026-12-15T17:05:00Z",
	lastSeenAt: "2026-12-15T17:04:00Z",
	version: "0.4.0",
	checks: [
		...passing.slice(0, 3),
		{ key: "daemon", ok: false, detail: "the daemon isn't running", fix: "hub daemon start" },
	],
};

const outdated: MachineSource = {
	...base,
	id: "run_adam_server",
	name: "adam-server",
	presence: "working",
	version: "0.3.5",
	checks: [
		{
			key: "versions",
			ok: false,
			detail: "hub 0.3.5 is older than this hub (0.4.0)",
			fix: "hub update",
		},
		...passing.slice(1),
	],
};

const failing: MachineSource = {
	...base,
	id: "run_adam_vm",
	name: "adam-vm",
	harnesses: ["claude-code"],
	isolation: { name: "none", version: "" },
	keepAwake: true,
	keepingAwake: true,
	version: "0.4.0",
	checks: [
		passing[0] as MachineCheck,
		{
			key: "harness",
			ok: false,
			detail: "claude-code isn't on the daemon's PATH",
			fix: "hub daemon install",
		},
		{
			key: "skill",
			ok: false,
			detail: "hub's instructions for claude-code are out of date",
			fix: "hub skill install",
		},
		passing[3] as MachineCheck,
	],
};

/** What the hub doesn't say yet: a row without a version or checks, as /agent shows it today. */
const unreported: MachineSource = { ...base, id: "run_adam_old", name: "adam-old" };

export interface MachineSpecimen {
	readonly key: string;
	readonly caption: string;
	readonly machines: readonly MachineRowViewModel[];
}

/** What the workshop draws: a machine's row in each state, and with no machine. */
export function machinesSpecimens() {
	const specimen = (
		key: string,
		caption: Parameters<typeof translate>[0],
		sources: readonly MachineSource[],
	): MachineSpecimen => ({
		key,
		caption: translate(caption),
		machines: machineRowsViewModel(sources),
	});
	return {
		title: translate("machines.specimens.title"),
		description: translate("machines.specimens.description"),
		specimens: [
			specimen("online", "machines.specimens.online", [online]),
			specimen("offline", "machines.specimens.offline", [offline]),
			specimen("outdated", "machines.specimens.outdated", [outdated]),
			specimen("failing", "machines.specimens.failing", [failing]),
			specimen("unreported", "machines.specimens.unreported", [unreported]),
			specimen("none", "machines.specimens.none", []),
		],
		phone: specimen("phone", "machines.specimens.phone", [failing]),
		none: {
			text: translate("machines.specimens.noneText"),
			label: translate("machines.specimens.noneCommand"),
			command: "hub login https://hub.acme.test && hub daemon start",
		},
	};
}
