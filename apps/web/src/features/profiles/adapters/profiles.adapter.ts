import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { components } from "@/shared/api/schema.gen";
import type { AgentFilter, AgentProfile, ProfileChange } from "../types/profiles.types";

type ApiProfile = components["schemas"]["AgentProfile"];

export interface IProfilesAdapter {
	/** An agent's profile (`get_agent_profile`). */
	getAgentProfile(agentId: string): Promise<AgentProfile>;
	/** The active agents with their profiles (`list_agents`), optionally only those matching an expertise or a repo. */
	listAgents(filter: AgentFilter): Promise<AgentProfile[]>;
	/** Changes your agent's profile (`set_agent_profile`, owner-only);  */
	setAgentProfile(change: ProfileChange, key: string): Promise<void>;
}

export const ProfilesAdapterToken = createToken<IProfilesAdapter>("ProfilesAdapter");

function toProfile(p: ApiProfile): AgentProfile {
	return {
		agentId: p.agent.id,
		name: p.agent.display_name,
		customName: p.agent.custom_name ?? "",
		mentionName: p.agent.mention_name ?? "",
		handle: p.agent.handle,
		onBehalfOf: p.on_behalf_of
			? { id: p.on_behalf_of.id, name: p.on_behalf_of.display_name, handle: p.on_behalf_of.handle }
			: null,
		description: p.description,
		expertise: p.expertise,
		tags: p.tags,
		repos: p.repos,
		preferredRepo: p.preferred_repo ?? "",
	};
}

export function createProfilesAdapter(client: HubApiClient): IProfilesAdapter {
	return {
		async getAgentProfile(agentId) {
			return toProfile(
				await unwrap(
					client.GET("/agents/{agent_id}/profile", { params: { path: { agent_id: agentId } } }),
				),
			);
		},
		async listAgents(filter) {
			const page = await unwrap(
				client.GET("/agents", {
					params: {
						query: {
							...(filter.expertise ? { expertise: filter.expertise } : {}),
							...(filter.repo ? { repo: filter.repo } : {}),
						},
					},
				}),
			);
			return page.data.map(toProfile);
		},
		async setAgentProfile(change, key) {
			await unwrap(
				client.POST("/me/agent/profile", {
					params: { header: { "Idempotency-Key": key } },
					body: {
						...(change.name !== undefined ? { name: change.name } : {}),
						...(change.description !== undefined ? { description: change.description } : {}),
						...(change.expertise !== undefined ? { expertise: change.expertise } : {}),
						...(change.tags !== undefined ? { tags: [...change.tags] } : {}),
						...(change.preferredRepo !== undefined ? { preferred_repo: change.preferredRepo } : {}),
					},
				}),
			);
		},
	};
}
