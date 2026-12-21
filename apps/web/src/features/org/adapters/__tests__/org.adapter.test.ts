import { describe, expect, it } from "vitest";
import { createHubApiClient } from "@/core/adapters/hub-api.adapter";
import { createOrgAdapter } from "../org.adapter";

interface Seen {
	readonly method: string;
	readonly path: string;
	readonly headers: Headers;
	readonly body: unknown;
}

/** An adapter over a hub that answers each request with the next of `answers`, and what it was asked. */
function adapterAnswering(...answers: unknown[]) {
	const seen: Seen[] = [];
	const client = createHubApiClient({
		baseUrl: "http://hub.test/v1",
		fetch: async (request) => {
			const text = await request.text();
			seen.push({
				method: request.method,
				path: new URL(request.url).pathname,
				headers: request.headers,
				body: text === "" ? null : JSON.parse(text),
			});
			return Response.json(answers.shift() ?? {});
		},
	});
	return { adapter: createOrgAdapter(client), seen };
}

describe("org adapter", () => {
	it("reads the public name", async () => {
		const { adapter, seen } = adapterAnswering({ name: "Acme" });

		expect(await adapter.getOrgName()).toBe("Acme");
		expect(seen.map((s) => `${s.method} ${s.path}`)).toEqual(["GET /v1/org"]);
	});

	it("reads the settings with their sources and the people who no longer match", async () => {
		const { adapter, seen } = adapterAnswering({
			name: "Acme",
			name_source: "database",
			domains: ["acme.test"],
			emails: ["carol@partner.test"],
			allow_list_source: "env",
			unmatched_people: 2,
			version: 3,
		});

		expect(await adapter.getSettings()).toEqual({
			name: "Acme",
			nameSource: "database",
			domains: ["acme.test"],
			emails: ["carol@partner.test"],
			allowListSource: "env",
			unmatchedPeople: 2,
			version: 3,
		});
		expect(seen.map((s) => s.path)).toEqual(["/v1/admin/org"]);
	});

	it("changes only what is given, with the version as If-Match and the key", async () => {
		const { adapter, seen } = adapterAnswering({});

		await adapter.setOrg({ name: "Acme", emails: [] }, 2, "key-1");

		expect(seen).toHaveLength(1);
		expect(seen[0]).toMatchObject({
			method: "PATCH",
			path: "/v1/admin/org",
			body: { name: "Acme", emails: [] },
		});
		expect(seen[0]?.headers.get("If-Match")).toBe('"2"');
		expect(seen[0]?.headers.get("Idempotency-Key")).toBe("key-1");
	});
});
