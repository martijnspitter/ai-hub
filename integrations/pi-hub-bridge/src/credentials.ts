import { readFileSync } from "node:fs";
import { homedir } from "node:os";
import { join } from "node:path";

// Resolves the hub server and token exactly like the `hub` CLI (internal/cli/client.go, credentials.go):
// server from $HUB_SERVER, else the local default; token from $HUB_TOKEN, else what `hub login` stored for that
// server in <config dir>/credentials.json, where the config dir is $HUB_CONFIG_DIR or <user config dir>/ai-hub.

export const defaultHubServer = "http://127.0.0.1:8080";

export interface HubConnectionConfig {
	server: string;
	/** Empty when neither $HUB_TOKEN nor `hub login` provides one. */
	token: string;
	tokenSource: "env" | "credentials" | "none";
}

export interface CredentialSources {
	env: Record<string, string | undefined>;
	platform: NodeJS.Platform;
	homeDir: string;
	/** Returns the file's contents, or undefined when it does not exist. */
	readFile: (path: string) => string | undefined;
}

export function resolveHubConnection(
	sources: CredentialSources = systemSources(),
): HubConnectionConfig {
	const server = (sources.env.HUB_SERVER || defaultHubServer).replace(/\/+$/, "");
	const envToken = sources.env.HUB_TOKEN;
	if (envToken) {
		return { server, token: envToken, tokenSource: "env" };
	}
	const raw = sources.readFile(credentialsPath(sources));
	if (raw === undefined) {
		return { server, token: "", tokenSource: "none" };
	}
	let parsed: unknown;
	try {
		parsed = JSON.parse(raw);
	} catch {
		throw new Error(`cannot read ${credentialsPath(sources)}: not valid JSON`);
	}
	const token = storedToken(parsed, server);
	return token
		? { server, token, tokenSource: "credentials" }
		: { server, token: "", tokenSource: "none" };
}

/** The CLI's config dir: $HUB_CONFIG_DIR, or Go's os.UserConfigDir() + "/ai-hub". */
export function hubConfigDir(sources: CredentialSources): string {
	const fromEnv = sources.env.HUB_CONFIG_DIR;
	if (fromEnv) {
		return fromEnv;
	}
	return join(userConfigDir(sources), "ai-hub");
}

export function credentialsPath(sources: CredentialSources): string {
	return join(hubConfigDir(sources), "credentials.json");
}

// Mirrors Go's os.UserConfigDir.
function userConfigDir({ env, platform, homeDir }: CredentialSources): string {
	if (platform === "win32") {
		return env.AppData || env.APPDATA || join(homeDir, "AppData", "Roaming");
	}
	if (platform === "darwin") {
		return join(homeDir, "Library", "Application Support");
	}
	const xdg = env.XDG_CONFIG_HOME;
	if (xdg?.startsWith("/")) {
		return xdg;
	}
	return join(homeDir, ".config");
}

function storedToken(file: unknown, server: string): string {
	if (typeof file !== "object" || file === null || !("servers" in file)) {
		return "";
	}
	const servers = file.servers;
	if (typeof servers !== "object" || servers === null) {
		return "";
	}
	const entry: unknown = (servers as Record<string, unknown>)[server];
	if (typeof entry !== "object" || entry === null || !("token" in entry)) {
		return "";
	}
	return typeof entry.token === "string" ? entry.token : "";
}

function systemSources(): CredentialSources {
	return {
		env: process.env,
		platform: process.platform,
		homeDir: homedir(),
		readFile: (path) => {
			try {
				return readFileSync(path, "utf8");
			} catch (err) {
				if ((err as NodeJS.ErrnoException).code === "ENOENT") {
					return undefined;
				}
				throw err;
			}
		},
	};
}
