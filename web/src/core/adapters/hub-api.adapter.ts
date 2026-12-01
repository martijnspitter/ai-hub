// The generated hub API client (ADR-0016): the only way the web talks HTTP to the hub. Never hand-write requests.
import createClient, { type Client } from "openapi-fetch";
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

export function createHubApiClient(options: {
	baseUrl?: string;
	fetch?: (request: Request) => Promise<Response>;
}): HubApiClient {
	return createClient<paths>({
		baseUrl: options.baseUrl ?? "/v1",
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
