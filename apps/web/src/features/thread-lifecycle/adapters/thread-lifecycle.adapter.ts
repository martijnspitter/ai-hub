import { type HubApiClient, HubApiProblem, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { OpenAsk } from "../types/thread-lifecycle.types";

export interface IThreadLifecycleAdapter {
	/**
	 * Closes a thread (`close_thread`); the state change arrives as `thread.closed`. Without `anyway` the hub refuses
	 * (`open_asks: refuse`) while asks are open for you, and the answer is those asks; with it, they are cancelled.
	 * Resolves to the open asks that stopped it, none when it went through.
	 */
	closeThread(threadId: string, anyway: boolean, key: string): Promise<readonly OpenAsk[]>;
	/** Archives a thread from any state (`archive_thread`), like `closeThread` otherwise; arrives as `thread.archived`. */
	archiveThread(threadId: string, anyway: boolean, key: string): Promise<readonly OpenAsk[]>;
}

export const ThreadLifecycleAdapterToken =
	createToken<IThreadLifecycleAdapter>("ThreadLifecycleAdapter");

/** The asks a 409 `thread_has_open_asks` names (`field` is the ask id, `detail` the question); null for any other problem. */
function openAsksOf(error: unknown): readonly OpenAsk[] | null {
	if (!(error instanceof HubApiProblem) || error.problem.code !== "thread_has_open_asks") {
		return null;
	}
	return (error.problem.errors ?? []).map((e) => ({ askId: e.field, question: e.detail }));
}

async function refusedAsks(call: Promise<unknown>): Promise<readonly OpenAsk[]> {
	try {
		await call;
		return [];
	} catch (error) {
		const asks = openAsksOf(error);
		if (asks === null) {
			throw error;
		}
		return asks;
	}
}

export function createThreadLifecycleAdapter(client: HubApiClient): IThreadLifecycleAdapter {
	const body = (anyway: boolean) => ({ open_asks: anyway ? "cancel" : "refuse" }) as const;
	return {
		closeThread: (threadId, anyway, key) =>
			refusedAsks(
				unwrap(
					client.POST("/threads/{thread_id}/close", {
						params: { path: { thread_id: threadId }, header: { "Idempotency-Key": key } },
						body: body(anyway),
					}),
				),
			),
		archiveThread: (threadId, anyway, key) =>
			refusedAsks(
				unwrap(
					client.POST("/threads/{thread_id}/archive", {
						params: { path: { thread_id: threadId }, header: { "Idempotency-Key": key } },
						body: body(anyway),
					}),
				),
			),
	};
}
