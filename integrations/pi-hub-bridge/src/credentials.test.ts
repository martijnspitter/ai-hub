import { describe, expect, it } from "vitest";
import { type CredentialSources, credentialsPath, resolveHubConnection } from "./credentials.ts";

function sources(
	overrides: Partial<CredentialSources> & { files?: Record<string, string> } = {},
): CredentialSources {
	const files = overrides.files ?? {};
	return {
		env: overrides.env ?? {},
		platform: overrides.platform ?? "linux",
		homeDir: overrides.homeDir ?? "/home/anna",
		readFile: overrides.readFile ?? ((path) => files[path]),
	};
}

const loginFile = (servers: Record<string, { token: string }>) =>
	JSON.stringify({
		servers: Object.fromEntries(
			Object.entries(servers).map(([s, c]) => [s, { ...c, handle: "anna" }]),
		),
	});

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
			sources({
				env: { HUB_SERVER: "https://hub.acme.test/", HUB_TOKEN: "test-token-env" },
				files: {
					"/home/anna/.config/ai-hub/credentials.json": loginFile({
						"https://hub.acme.test": { token: "stored" },
					}),
				},
			}),
		);
		expect(result).toEqual({
			server: "https://hub.acme.test",
			token: "test-token-env",
			tokenSource: "env",
		});
	});

	it("reads the token `hub login` stored for that server", () => {
		const result = resolveHubConnection(
			sources({
				env: { HUB_SERVER: "http://127.0.0.1:8100" },
				files: {
					"/home/anna/.config/ai-hub/credentials.json": loginFile({
						"http://127.0.0.1:8080": { token: "test-token-default" },
						"http://127.0.0.1:8100": { token: "test-token-lane" },
					}),
				},
			}),
		);
		expect(result).toEqual({
			server: "http://127.0.0.1:8100",
			token: "test-token-lane",
			tokenSource: "credentials",
		});
	});

	it("has no token for a server nobody signed in to", () => {
		const result = resolveHubConnection(
			sources({
				env: { HUB_SERVER: "https://other.acme.test" },
				files: {
					"/home/anna/.config/ai-hub/credentials.json": loginFile({
						"http://127.0.0.1:8080": { token: "x" },
					}),
				},
			}),
		);
		expect(result.tokenSource).toBe("none");
		expect(result.token).toBe("");
	});

	it("reports a broken credentials file", () => {
		expect(() =>
			resolveHubConnection(
				sources({ files: { "/home/anna/.config/ai-hub/credentials.json": "{" } }),
			),
		).toThrow(/not valid JSON/);
	});
});

describe("credentialsPath", () => {
	it("uses HUB_CONFIG_DIR first", () => {
		expect(credentialsPath(sources({ env: { HUB_CONFIG_DIR: "/tmp/hub-test" } }))).toBe(
			"/tmp/hub-test/credentials.json",
		);
	});

	it("follows Go's os.UserConfigDir per platform", () => {
		expect(credentialsPath(sources({ platform: "darwin", homeDir: "/Users/anna" }))).toBe(
			"/Users/anna/Library/Application Support/ai-hub/credentials.json",
		);
		expect(credentialsPath(sources({ env: { XDG_CONFIG_HOME: "/xdg" } }))).toBe(
			"/xdg/ai-hub/credentials.json",
		);
		expect(credentialsPath(sources({ env: { XDG_CONFIG_HOME: "relative" } }))).toBe(
			"/home/anna/.config/ai-hub/credentials.json",
		);
	});
});
