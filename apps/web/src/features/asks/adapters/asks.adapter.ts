import { type HubApiClient, HubApiProblem, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import { type AskDetails, toAskDetail } from "../types/ask.types";

export interface IAsksAdapter {
	/**
	 * What the asker handed over with an ask (`get_ask`); null when it handed over nothing or you may not read the ask
	 * (the hub answers 404, which only means there is no context to show).
	 */
	getAskDetails(askId: string): Promise<AskDetails | null>;
}

export const AsksAdapterToken = createToken<IAsksAdapter>("AsksAdapter");

export function createAsksAdapter(client: HubApiClient): IAsksAdapter {
	return {
		async getAskDetails(askId) {
			try {
				const ask = await unwrap(
					client.GET("/asks/{ask_id}", { params: { path: { ask_id: askId } } }),
				);
				return toAskDetail(ask);
			} catch (error) {
				if (error instanceof HubApiProblem && error.problem.status === 404) {
					return null;
				}
				throw error;
			}
		},
	};
}
