import createClient from "openapi-fetch";
import { describe, expect, it } from "vitest";
import type { components, paths } from "../schema.gen";

describe("generated API types", () => {
	it("types get_server_info from the spec end to end", async () => {
		const body: components["schemas"]["ServerInfo"] = {
			version: "1.2.3",
			api_version: "0.1.0",
			instance_id: "6ad4d4d7-7101-4405-b822-8604a387dd78",
			dev: true,
			build: "dev",
			install_command: "",
		};
		const requested: string[] = [];
		const client = createClient<paths>({
			baseUrl: "http://hub.test/v1",
			fetch: async (request: Request) => {
				requested.push(request.url);
				return new Response(JSON.stringify(body), {
					status: 200,
					headers: { "Content-Type": "application/json" },
				});
			},
		});

		const { data, error } = await client.GET("/info");

		expect(error).toBeUndefined();
		expect(data?.api_version).toBe("0.1.0");
		expect(requested).toEqual(["http://hub.test/v1/info"]);
	});
});
