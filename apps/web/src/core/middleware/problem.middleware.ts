import type { UnknownAction } from "@reduxjs/toolkit";
import { HubApiProblem, HubUnreachable } from "../adapters/hub-api.adapter";
import type { CommandFailure } from "../commands/command";
import type { Middleware } from "../commands/command-bus";
import { noticeRaised } from "../store/notices.slice";

/** The failure code for requests that never reached the hub. Translated like any problem code. */
export const HUB_UNREACHABLE = "hub_unreachable";

/**
 * Maps API problem+json (and an unreachable hub) to a typed failure result plus a user-visible notice. Anything else
 * is a bug and is rethrown.
 */
export function createProblemMiddleware(dispatch: (action: UnknownAction) => void): Middleware {
	return async (command, next) => {
		try {
			return await next(command);
		} catch (error) {
			const failure = toFailure(error);
			if (!failure) {
				throw error;
			}
			if (!command.meta.quietFailure) {
				dispatch(noticeRaised(failure));
			}
			return { ok: false, failure };
		}
	};
}

function toFailure(error: unknown): CommandFailure | null {
	if (error instanceof HubApiProblem) {
		const { code, title, hint, status, detail, errors } = error.problem;
		return {
			code,
			title,
			status,
			...(hint ? { hint } : {}),
			...(detail ? { detail } : {}),
			...(errors && errors.length > 0
				? { fields: errors.map((e) => ({ field: e.field, code: e.code, detail: e.detail })) }
				: {}),
		};
	}
	if (error instanceof HubUnreachable) {
		return { code: HUB_UNREACHABLE, title: error.message };
	}
	return null;
}
