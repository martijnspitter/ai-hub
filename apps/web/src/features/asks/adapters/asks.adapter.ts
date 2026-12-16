import { type HubApiClient, HubApiProblem, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import { type AskRead, toAskDetail } from "../types/ask.types";

export interface IAsksAdapter {
	/**
	 * What the asker handed over with an ask (`get_ask`), null when it handed over nothing, and the note its answer came
	 * with (#734). Both null for an ask you may not read (the hub answers 404: there is nothing to show).
	 */
	getAsk(askId: string): Promise<AskRead>;
	/** Answers an ask that is for you (`answer_ask`). */
	answerAsk(askId: string, answer: string, key: string, note?: string): Promise<void>;
}

export const AsksAdapterToken = createToken<IAsksAdapter>("AsksAdapter");

export function createAsksAdapter(client: HubApiClient): IAsksAdapter {
	return {
		async answerAsk(askId, answer, key, note) {
			await unwrap(
				client.POST("/asks/{ask_id}/answer", {
					params: { path: { ask_id: askId }, header: { "Idempotency-Key": key } },
					body: note ? { answer, note } : { answer },
				}),
			);
		},
		async getAsk(askId) {
			try {
				const ask = await unwrap(
					client.GET("/asks/{ask_id}", { params: { path: { ask_id: askId } } }),
				);
				return {
					details: toAskDetail(ask),
					answerNote:
						ask.answer_note && ask.answered_by
							? { note: ask.answer_note, threadId: ask.thread_id, answeredBy: ask.answered_by.id }
							: null,
				};
			} catch (error) {
				if (error instanceof HubApiProblem && error.problem.status === 404) {
					return { details: null, answerNote: null };
				}
				throw error;
			}
		},
	};
}
