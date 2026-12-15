import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { SwarmChannel, SwarmSettings } from "../../types/swarms.types";
import {
	selectSwarmChanges,
	selectSwarmChannel,
	selectSwarmSettings,
	selectSwarmSettingsDraft,
	swarmChannelLoaded,
	swarmSettingsDraftChanged,
	swarmSettingsLoaded,
	swarmsReducer,
} from "../swarms.slice";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const channel: SwarmChannel = {
	swarm: { id: "swm_1", title: "Migrate tests", working: true, subAgents: [] },
	threads: {},
};
const settings: SwarmSettings = {
	model: "",
	subAgentModel: "",
	maxSubAgents: 4,
};

function event(type: string, payload: Record<string, unknown> = {}): HubEvent {
	return {
		seq: 1,
		id: "evt_1",
		type,
		occurred_at: "2026-12-01T10:05:00Z",
		actor: anna,
		subject: "swarm:swm_1",
		payload,
	};
}

const state = (...actions: Parameters<typeof swarmsReducer>[1][]) =>
	actions.reduce(swarmsReducer, swarmsReducer(undefined, { type: "@@init" }));
const root = (swarms: ReturnType<typeof state>) => ({ swarms });

describe("swarms slice", () => {
	it("keeps the channels and settings it read", () => {
		const s = state(swarmChannelLoaded(channel), swarmSettingsLoaded(settings));
		expect(selectSwarmChannel(root(s), "swm_1")).toEqual(channel);
		expect(selectSwarmChannel(root(s), "swm_2")).toBeNull();
		expect(selectSwarmSettings(root(s))).toEqual(settings);
	});

	it("counts the events of a swarm and of messages, so an open channel is read again", () => {
		const s = state(
			eventsReceived([
				event("swarm.sub_agent_finished"),
				event("message.posted"),
				event("inbox.item_created"),
			]),
		);
		expect(selectSwarmChanges(root(s))).toBe(2);
	});

	it("changes the settings it holds on swarm.settings_updated", () => {
		const s = state(
			swarmSettingsLoaded(settings),
			eventsReceived([
				event("swarm.settings_updated", {
					agent_id: "agt_anna",
					model: "opus",
					sub_agent_model: "sonnet",
					max_sub_agents: 2,
				}),
			]),
		);
		expect(selectSwarmSettings(root(s))).toEqual({
			model: "opus",
			subAgentModel: "sonnet",
			maxSubAgents: 2,
		});
		// An event of an owner who never chose a number says 0: the default applies.
		expect(
			selectSwarmSettings(
				root(
					state(
						swarmSettingsLoaded({ ...settings, maxSubAgents: 6 }),
						eventsReceived([
							event("swarm.settings_updated", {
								agent_id: "agt_anna",
								model: "x",
								sub_agent_model: "",
								max_sub_agents: 0,
							}),
						]),
					),
				),
			)?.maxSubAgents,
		).toBe(4);
		// Nothing read yet: nothing to change, the next read has them.
		expect(
			selectSwarmSettings(
				root(
					state(
						eventsReceived([
							event("swarm.settings_updated", {
								agent_id: "a",
								model: "x",
								sub_agent_model: "",
								max_sub_agents: 0,
							}),
						]),
					),
				),
			),
		).toBeNull();
	});

	it("keeps what is typed per view scope until the scope ends", () => {
		const typed = state(swarmSettingsDraftChanged({ scope: "s1", change: { model: "opus" } }));
		expect(selectSwarmSettingsDraft(root(typed), "s1")).toEqual({ model: "opus" });
		expect(selectSwarmSettingsDraft(root(typed), "s2")).toBeNull();
		const ended = swarmsReducer(typed, viewScopeEnded("s1"));
		expect(selectSwarmSettingsDraft(root(ended), "s1")).toBeNull();
	});

	it("forgets everything when signed out", () => {
		const s = state(swarmChannelLoaded(channel), swarmSettingsLoaded(settings), signedOut());
		expect(selectSwarmChannel(root(s), "swm_1")).toBeNull();
		expect(selectSwarmSettings(root(s))).toBeNull();
	});
});
