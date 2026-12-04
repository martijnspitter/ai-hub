import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import type { Swarm } from "../types/swarms.types";

/** One row of the swarm list: its title, where it opens and how many sub-agents it has. */
export function swarmRowViewModel(swarm: Swarm) {
	return {
		id: swarm.id,
		title: swarm.title,
		href: paths.swarm(swarm.id),
		summary: translate(
			swarm.subAgents.length === 1 ? "swarms.list.subAgents.one" : "swarms.list.subAgents.other",
			{ count: swarm.subAgents.length },
		),
	};
}
