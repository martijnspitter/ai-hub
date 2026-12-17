// Public surface of the machines feature (#813): one row for a machine your agent runs on, and the check lines under it
// (✓ or ✗ with what was found and the fix). /agent, Settings → My agent and Get started draw these views, so they never differ.

export { machinesFeature } from "./machines.feature";
export {
	checkViewModel,
	factViewModel,
	machineRowsViewModel,
} from "./services/machines.mapper";
export type {
	CheckViewModel,
	FactViewModel,
	MachineCheck,
	MachineRowViewModel,
	MachineSource,
} from "./types/machines.types";
export { CommandView } from "./views/command.view";
export { FactView } from "./views/fact.view";
export { MachineChecksView } from "./views/machine-checks.view";
export { MachineListView } from "./views/machine-list.view";
