// The generated hub API client (ADR-0016): the only way the web talks HTTP to the hub. Never hand-write requests.
import createClient, { type Client } from "openapi-fetch";
import { apiVersion } from "@/shared/api/api-version";
import type { components, paths } from "@/shared/api/schema.gen";
import { createToken } from "../di/container";

export type HubApiClient = Client<paths>;
export type Problem = components["schemas"]["Problem"];

export const HubApiClientToken = createToken<HubApiClient>("HubApiClient");

/** The hub answered with problem+json. */
export class HubApiProblem extends Error {
	readonly problem: Problem;

	constructor(problem: Problem) {
		super(`${problem.code}: ${problem.title}`);
		this.name = "HubApiProblem";
		this.problem = problem;
	}
}

/** The request never got an answer from the hub (offline, server down, CORS, aborted). */
export class HubUnreachable extends Error {
	constructor(cause: unknown) {
		super("the hub is unreachable", { cause });
		this.name = "HubUnreachable";
	}
}

/**
 * Sent on every request. The session cookie authenticates the web app, and the hub rejects unsafe requests that carry
 * it without this header (CSRF protection, `cookieAuth` in packages/api/openapi.yaml).
 */
export const csrfHeaders = { "Hub-CSRF": "1" } as const;

/**
 * Sent on every request: the API version this build speaks, so a hub it's incompatible with (a tab left open across a
 * hub upgrade) refuses with `client_incompatible` before anything runs (packages/api/AGENTS.md).
 */
export const clientVersionHeaders = { "Hub-Client-Version": apiVersion } as const;

export function createHubApiClient(options: {
	baseUrl?: string;
	fetch?: (request: Request) => Promise<Response>;
}): HubApiClient {
	return createClient<paths>({
		baseUrl: options.baseUrl ?? "/v1",
		headers: { ...csrfHeaders, ...clientVersionHeaders },
		...(options.fetch ? { fetch: options.fetch } : {}),
	});
}

type FetchResult<T> = { data?: T; error?: unknown; response: Response };

/** Awaits an openapi-fetch call and returns its data, or throws `HubApiProblem` / `HubUnreachable`. */
export async function unwrap<T>(call: Promise<FetchResult<T>>): Promise<T> {
	let result: FetchResult<T>;
	try {
		result = await call;
	} catch (cause) {
		throw new HubUnreachable(cause);
	}
	if (result.error !== undefined || result.data === undefined) {
		throw new HubApiProblem(toProblem(result.error, result.response));
	}
	return result.data;
}

/** Like `unwrap`, for operations that answer 204 No Content. */
export async function unwrapNoContent(call: Promise<FetchResult<unknown>>): Promise<void> {
	let result: FetchResult<unknown>;
	try {
		result = await call;
	} catch (cause) {
		throw new HubUnreachable(cause);
	}
	if (!result.response.ok) {
		throw new HubApiProblem(toProblem(result.error, result.response));
	}
}

function toProblem(error: unknown, response: Response): Problem {
	if (isProblem(error)) {
		return error;
	}
	return {
		type: "about:blank",
		title: response.statusText || "Unexpected response",
		status: response.status,
		code: "unexpected_response",
	};
}

function isProblem(value: unknown): value is Problem {
	return (
		typeof value === "object" &&
		value !== null &&
		typeof (value as Problem).code === "string" &&
		typeof (value as Problem).title === "string"
	);
}
