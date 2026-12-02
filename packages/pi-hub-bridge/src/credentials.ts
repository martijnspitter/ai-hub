import { readFileSync } from "node:fs";

// Resolves the hub server and the agent token the bridge uses (ADR-0027: harness integrations get agent tokens only,
// never the owner's sign-in). Server from $HUB_SERVER, else the local default; token from $HUB_TOKEN, else the file
// in $HUB_TOKEN_FILE (minted once with `hub agent token --out <file>`). The `hub` CLI reads both the same way, so the
// agent's `hub reply` in pi's shell acts as the agent too.

export const defaultHubServer = "http://127.0.0.1:8080";

/** How the owner gives the bridge an agent token, shown whenever it has none or the wrong kind. */
export const agentTokenHint =
	"Mint one with `hub agent token --name pi --out ~/.config/ai-hub/agent-token`, then start pi with HUB_TOKEN_FILE=~/.config/ai-hub/agent-token";

export interface HubConnectionConfig {
	server: string;
	/** Empty when neither $HUB_TOKEN nor $HUB_TOKEN_FILE provides one. */
	token: string;
	tokenSource: "env" | "file" | "none";
	/** The token file, when the token came from $HUB_TOKEN_FILE. */
	tokenFile?: string;
}

export interface CredentialSources {
	env: Record<string, string | undefined>;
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
	const tokenFile = sources.env.HUB_TOKEN_FILE;
	if (!tokenFile) {
		return { server, token: "", tokenSource: "none" };
	}
	const raw = sources.readFile(tokenFile);
	if (raw === undefined) {
		throw new Error(`HUB_TOKEN_FILE ${tokenFile} does not exist. ${agentTokenHint}`);
	}
	const token = raw.trim();
	return token
		? { server, token, tokenSource: "file", tokenFile }
		: { server, token: "", tokenSource: "none", tokenFile };
}

function systemSources(): CredentialSources {
	return {
		env: process.env,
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
