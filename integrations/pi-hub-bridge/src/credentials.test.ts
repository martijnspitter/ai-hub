import { describe, expect, it } from "vitest";
import { type CredentialSources, resolveHubConnection } from "./credentials.ts";

function sources(
	env: Record<string, string> = {},
	files: Record<string, string> = {},
): CredentialSources {
	return { env, readFile: (path) => files[path] };
}

describe("resolveHubConnection", () => {
	it("defaults to the local hub without a token", () => {
		expect(resolveHubConnection(sources())).toEqual({
			server: "http://127.0.0.1:8080",
			token: "",
			tokenSource: "none",
		});
	});

	it("prefers HUB_SERVER (without trailing slash) and HUB_TOKEN", () => {
		const result = resolveHubConnection(
			sources(
				{
					HUB_SERVER: "https://hub.acme.test/",
					HUB_TOKEN: "test-token-env",
					HUB_TOKEN_FILE: "/home/anna/.config/ai-hub/agent-token",
				},
				{ "/home/anna/.config/ai-hub/agent-token": "test-token-file\n" },
			),
		);
		expect(result).toEqual({
			server: "https://hub.acme.test",
			token: "test-token-env",
			tokenSource: "env",
		});
	});

	it("reads the agent token from HUB_TOKEN_FILE", () => {
		const result = resolveHubConnection(
			sources(
				{ HUB_TOKEN_FILE: "/home/anna/.config/ai-hub/agent-token" },
				{ "/home/anna/.config/ai-hub/agent-token": "  test-token-file\n" },
			),
		);
		expect(result).toEqual({
			server: "http://127.0.0.1:8080",
			token: "test-token-file",
			tokenSource: "file",
			tokenFile: "/home/anna/.config/ai-hub/agent-token",
		});
	});

	it("never falls back to the owner's `hub login` credentials", () => {
		const result = resolveHubConnection(
			sources(
				{ HUB_CONFIG_DIR: "/tmp/hub-test" },
				{ "/tmp/hub-test/credentials.json": '{"servers":{"http://127.0.0.1:8080":{"token":"x"}}}' },
			),
		);
		expect(result.tokenSource).toBe("none");
		expect(result.token).toBe("");
	});

	it("says how to mint the token when HUB_TOKEN_FILE is missing", () => {
		expect(() => resolveHubConnection(sources({ HUB_TOKEN_FILE: "/nope" }))).toThrow(
			/HUB_TOKEN_FILE \/nope does not exist\. Mint one with `hub agent token/,
		);
	});
});
