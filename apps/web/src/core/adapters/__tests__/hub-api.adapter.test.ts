import { describe, expect, it } from "vitest";
import { apiVersion } from "@/shared/api/api-version.gen";
import {
	createHubApiClient,
	HubApiProblem,
	HubUnreachable,
	type Problem,
	unwrap,
	unwrapNoContent,
} from "../hub-api.adapter";

const notFound: Problem = {
	type: "about:blank",
	title: "Not Found",
	status: 404,
	code: "not_found",
	hint: "See GET /v1/openapi.json for the available operations.",
};

function clientAnswering(response: () => Response | Promise<Response>) {
	return createHubApiClient({ baseUrl: "http://hub.test/v1", fetch: async () => response() });
}

describe("hub API adapter", () => {
	it("returns data for a successful call", async () => {
		const client = clientAnswering(() =>
			Response.json({ version: "1.0.0", api_version: "0.1.0", instance_id: "x", dev: false }),
		);

		await expect(unwrap(client.GET("/info"))).resolves.toMatchObject({ version: "1.0.0" });
	});

	it("throws HubApiProblem with the server's problem+json", async () => {
		const client = clientAnswering(
			() =>
				new Response(JSON.stringify(notFound), {
					status: 404,
					headers: { "Content-Type": "application/problem+json" },
				}),
		);

		const error = await unwrap(client.GET("/info")).catch((e: unknown) => e);

		expect(error).toBeInstanceOf(HubApiProblem);
		expect((error as HubApiProblem).problem).toEqual(notFound);
	});

	it("turns a non-problem error body into an unexpected_response problem", async () => {
		const client = clientAnswering(
			() => new Response("bad gateway", { status: 502, statusText: "Bad Gateway" }),
		);

		const error = await unwrap(client.GET("/info")).catch((e: unknown) => e);

		expect((error as HubApiProblem).problem).toMatchObject({
			code: "unexpected_response",
			status: 502,
			title: "Bad Gateway",
		});
	});

	it("sends the CSRF header the session cookie requires, and the API version it speaks", async () => {
		const seen: Request[] = [];
		const client = createHubApiClient({
			baseUrl: "http://hub.test/v1",
			fetch: async (request) => {
				seen.push(request);
				return new Response(null, { status: 204 });
			},
		});

		await client.DELETE("/auth/session");

		expect(seen[0]?.headers.get("Hub-CSRF")).toBe("1");
		expect(seen[0]?.headers.get("Hub-Client-Version")).toBe(apiVersion);
	});

	it("accepts 204 No Content and still throws problems for operations without a body", async () => {
		const ok = clientAnswering(() => new Response(null, { status: 204 }));
		await expect(unwrapNoContent(ok.DELETE("/auth/session"))).resolves.toBeUndefined();

		const failing = clientAnswering(
			() =>
				new Response(JSON.stringify({ ...notFound, status: 403, code: "csrf_header_missing" }), {
					status: 403,
					headers: { "Content-Type": "application/problem+json" },
				}),
		);
		const error = await unwrapNoContent(failing.DELETE("/auth/session")).catch((e: unknown) => e);
		expect((error as HubApiProblem).problem.code).toBe("csrf_header_missing");
	});

	it("throws HubUnreachable when fetch fails", async () => {
		const client = clientAnswering(() => Promise.reject(new TypeError("Failed to fetch")));

		await expect(unwrap(client.GET("/info"))).rejects.toBeInstanceOf(HubUnreachable);
	});
});
