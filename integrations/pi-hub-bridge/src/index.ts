import { basename } from "node:path";
import { type BridgeState, type BridgeStatus, HubBridge } from "./bridge.ts";
import { resolveHubConnection } from "./credentials.ts";
import { frameInboxItem, hubMessageType } from "./framing.ts";
import { HubClient } from "./hub-client.ts";
import type { PiContext, PiExtensionApi } from "./pi-api.ts";
import { statusLine, statusReport } from "./status.ts";
import { registerHubTools } from "./tools.ts";

// pi hub bridge: delivers this agent's AI Hub inbox into the running pi session (issue #67). Off by default;
// `/hub on` or HUB_BRIDGE=1 turns it on. It also registers the hub_* tools (#127), inactive unless enabled with
// --tools (hub daemon's talk mode does). See README.md.

const statusKey = "hub";
const subcommands = [
	{ value: "on", label: "on", description: "Deliver hub messages to this session" },
	{ value: "off", label: "off", description: "Stop delivering hub messages" },
	{ value: "status", label: "status", description: "Show the bridge's state" },
];
const problemStates: ReadonlySet<BridgeState> = new Set([
	"no_agent_token",
	"unreachable",
	"failing",
]);

export default function piHubBridge(pi: PiExtensionApi): void {
	let ctx: PiContext | undefined;
	let bridge: HubBridge | undefined;
	let previousState: BridgeState = "off";
	let shownLine: string | undefined;

	const sessionLabel = (): string =>
		process.env.HUB_SESSION_LABEL ||
		pi.getSessionName() ||
		`pi · ${basename(ctx?.cwd ?? process.cwd())}`;

	// UI calls must never break the loop (e.g. a context that went stale while a delivery finished).
	const notify = (message: string, type: "info" | "warning" | "error" = "info"): void => {
		try {
			if (ctx?.hasUI) {
				ctx.ui.notify(message, type);
			}
		} catch {
			// Nothing to show it on.
		}
	};

	const onStatus = (status: BridgeStatus): void => {
		const line = statusLine(status);
		if (line !== shownLine) {
			shownLine = line;
			try {
				ctx?.ui.setStatus(statusKey, line);
			} catch {
				// Nothing to show it on.
			}
		}
		if (status.state !== previousState) {
			if (problemStates.has(status.state) && !problemStates.has(previousState)) {
				notify(
					`Hub bridge: ${status.problem ?? status.state}. Retrying in the background.`,
					"warning",
				);
			}
			if (status.state === "listening" && status.me) {
				notify(
					problemStates.has(previousState)
						? `Hub bridge: connected again to ${status.server}.`
						: `Hub bridge on: delivering messages for @${status.me.acting_as.handle} from ${status.server}.`,
				);
			}
			previousState = status.state;
		}
	};

	// The agent token's file, if it came from one, so the agent's `hub reply` names it too.
	let tokenFile: string | undefined;

	const createBridge = (): HubBridge =>
		new HubBridge({
			connect: () => {
				const connection = resolveHubConnection();
				tokenFile = connection.tokenFile;
				return new HubClient({ server: connection.server, token: connection.token, sessionLabel });
			},
			deliver: ({ item, me, thread }) => {
				const delivery = frameInboxItem({
					item,
					me,
					thread,
					sessionLabel: sessionLabel(),
					tokenFile,
				});
				pi.sendMessage(
					{
						customType: hubMessageType,
						content: delivery.content,
						display: true,
						details: delivery.details,
					},
					// The owner's messages start a turn when idle and wait for the current run when busy;
					// anyone else's are only added to the conversation, for the owner to decide on.
					delivery.fromOwner
						? { triggerTurn: true, deliverAs: "followUp" }
						: { triggerTurn: false },
				);
				if (!delivery.fromOwner) {
					notify(
						`Hub: @${item.message.author.handle} wrote to your agent. It's in the conversation; your agent asks you before acting on it.`,
					);
				}
			},
			onStatus,
			onWarning: (message) => notify(`Hub bridge: ${message}`, "warning"),
		});

	const turnOn = (): void => {
		bridge ??= createBridge();
		bridge.start();
	};

	const turnOff = async (): Promise<void> => {
		await bridge?.stop();
	};

	registerHubTools(pi, {
		connect: () => {
			const connection = resolveHubConnection();
			return new HubClient({
				server: connection.server,
				token: connection.token,
				sessionLabel,
				trigger: process.env.HUB_TRIGGER || undefined,
			});
		},
	});

	pi.on("session_start", (_event, startCtx) => {
		ctx = startCtx;
		if (["1", "true"].includes(process.env.HUB_BRIDGE ?? "")) {
			turnOn();
		}
	});

	pi.on("session_shutdown", async () => {
		await turnOff();
		ctx = undefined;
	});

	pi.registerCommand("hub", {
		description: "Hub bridge: deliver AI Hub messages to this session (/hub on|off|status)",
		getArgumentCompletions: (prefix) => {
			const matches = subcommands.filter((s) => s.value.startsWith(prefix.trim()));
			return matches.length > 0 ? matches : null;
		},
		handler: async (args, commandCtx) => {
			ctx ??= commandCtx;
			const show = (message: string, type: "info" | "warning" | "error" = "info"): void =>
				commandCtx.ui.notify(message, type);
			switch (args.trim()) {
				case "on":
					if (bridge?.running) {
						show("Hub bridge is already on.");
						return;
					}
					turnOn();
					return;
				case "off":
					if (!bridge?.running) {
						show("Hub bridge is already off.");
						return;
					}
					await turnOff();
					show("Hub bridge off: hub messages stay in your agent's inbox.");
					return;
				case "":
				case "status": {
					const status = bridge?.status ?? {
						state: "off",
						server: undefined,
						me: undefined,
						delivered: 0,
						problem: undefined,
						retryInMs: undefined,
					};
					show(statusReport(status, resolveServer()));
					return;
				}
				default:
					show("Usage: /hub on | off | status", "warning");
			}
		},
	});
}

function resolveServer(): string {
	try {
		return resolveHubConnection().server;
	} catch (err) {
		return err instanceof Error ? err.message : String(err);
	}
}
