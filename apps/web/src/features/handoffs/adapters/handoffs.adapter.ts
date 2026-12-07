import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { components } from "@/shared/api/schema.gen";
import type { HandoffAgent, HandoffRequest } from "../types/handoffs.types";

type ApiProfile = components["schemas"]["AgentProfile"];

export interface IHandoffsAdapter {
	/** The agents with their profiles (`list_agents`, the first page). */
	listAgents(): Promise<HandoffAgent[]>;
	/** Asks an agent to take on work (`create_handoff`); the card and the owner's approval card follow as events. */
	createHandoff(request: HandoffRequest, key: string): Promise<void>;
}

export const HandoffsAdapterToken = createToken<IHandoffsAdapter>("HandoffsAdapter");

function toAgent(p: ApiProfile): HandoffAgent {
	return {
		agentId: p.agent.id,
		name: p.agent.display_name,
		handle: p.agent.handle,
		owner: p.on_behalf_of ? { id: p.on_behalf_of.id, name: p.on_behalf_of.display_name } : null,
		description: p.description,
		expertise: p.expertise,
		tags: p.tags,
		repos: p.repos,
	};
}

export function createHandoffsAdapter(client: HubApiClient): IHandoffsAdapter {
	return {
		async listAgents() {
			const page = await unwrap(client.GET("/agents", { params: { query: { limit: 200 } } }));
			return page.data.map(toAgent);
		},
		async createHandoff(request, key) {
			await unwrap(
				client.POST("/handoffs", {
					params: { header: { "Idempotency-Key": key } },
					body: {
						agent: request.agent,
						thread_id: request.threadId,
						what: request.what,
						...(request.repo !== "" ? { repo: request.repo } : {}),
					},
				}),
			);
		},
	};
}
