import { randomUUID } from "node:crypto";
import { hostname } from "node:os";
import { basename } from "node:path";
import { type BridgeState, type BridgeStatus, HubBridge } from "./bridge.ts";
import { resolveHubConnection } from "./credentials.ts";
import { frameInboxItem, hubMessageType } from "./framing.ts";
import { HubClient } from "./hub-client.ts";
import type { PiContext, PiExtensionApi } from "./pi-api.ts";
import { type SessionScope, statusLine, statusReport } from "./status.ts";
import { SessionThreads, ThreadBusyError, threadsWrittenIn } from "./threads.ts";
import { registerHubTools } from "./tools.ts";

// pi hub bridge: delivers this agent's AI Hub inbox into the running pi session (issue #67). Off by default;
// `/hub on` or HUB_BRIDGE=1 turns it on for this session's own threads (#83), `/hub on --all` or HUB_BRIDGE=all
// for every thread. It also registers the hub_* tools (#127), inactive unless enabled with --tools (hub daemon's
// talk mode does). See README.md.

const statusKey = "hub";
const subcommands = [
	{ value: "on", label: "on", description: "Deliver this session's threads to it" },
	{ value: "on --all", label: "on --all", description: "Deliver every thread to this session" },
	{ value: "off", label: "off", description: "Stop delivering; give this session's threads back" },
	{
		value: "take",
		label: "take",
		description: "Take a thread into this session: /hub take <thread>",
	},
	{ value: "release", label: "release", description: "Give a thread back: /hub release <thread>" },
	{ value: "status", label: "status", description: "Show the bridge's state and threads" },
];
const usage = "Usage: /hub on [--all] | off | take <thread> | release <thread> | status";
/** The commands and tools whose output names the threads this session wrote in. */
const writingTools = new Set(["hub_reply", "hub_post", "hub_dm"]);
const hubWriteCommand = /(^|[\s;&|(])hub\s+(reply|post|dm)\b/;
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
	let mode: SessionScope["mode"] = "own";
	let waiting: number | undefined;
	const fallbackSessionId = randomUUID();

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

	const hubClient = (): HubClient => {
		const connection = resolveHubConnection();
		return new HubClient({
			server: connection.server,
			token: connection.token,
			sessionLabel,
			trigger: process.env.HUB_TRIGGER || undefined,
			repo: process.env.HUB_REPO || undefined,
		});
	};

	const threads = new SessionThreads({
		connect: hubClient,
		piSessionId: () => {
			try {
				return ctx?.sessionManager.getSessionId() || fallbackSessionId;
			} catch {
				return fallbackSessionId;
			}
		},
		host: hostname(),
	});

	const scope = (): SessionScope => ({ mode, threads: threads.threads, waiting });

	const currentStatus = (): BridgeStatus =>
		bridge?.status ?? {
			state: "off",
			server: undefined,
			me: undefined,
			delivered: 0,
			problem: undefined,
			retryInMs: undefined,
		};

	const showLine = (status: BridgeStatus): void => {
		const line = statusLine(status, scope());
		if (line !== shownLine) {
			shownLine = line;
			try {
				ctx?.ui.setStatus(statusKey, line);
			} catch {
				// Nothing to show it on.
			}
		}
	};

	const onStatus = (status: BridgeStatus): void => {
		showLine(status);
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
						: mode === "all"
							? `Hub bridge on: delivering every thread for @${status.me.acting_as.handle} from ${status.server}.`
							: `Hub bridge on: delivering this session's threads for @${status.me.acting_as.handle} from ${status.server}. Threads you reply in come here; /hub take <thread> takes another.`,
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
			// This session's threads only (holding their sessions), or every thread.
			holder: () => (mode === "own" ? threads.holder : undefined),
			afterPoll: async (signal) => {
				if (mode !== "own") {
					return;
				}
				const lost = await threads.renewIfDue(signal);
				if (lost.length > 0) {
					notify(
						`Hub bridge: another process took ${lost.join(", ")}; it no longer comes to this session.`,
						"warning",
					);
				}
				waiting = await threads.waitingElsewhere(signal);
				showLine(currentStatus());
			},
			onStatus,
			onWarning: (message) => notify(`Hub bridge: ${message}`, "warning"),
		});

	const turnOn = (newMode: SessionScope["mode"]): void => {
		mode = newMode;
		waiting = undefined;
		bridge ??= createBridge();
		bridge.start();
		showLine(currentStatus());
	};

	/** Stops delivering and gives this session's threads back to the daemon. */
	const turnOff = async (): Promise<void> => {
		await bridge?.stop();
		await threads.releaseAll();
		waiting = undefined;
	};

	/** Binds a thread this session wrote in, while it takes only its own threads. */
	const bindWritten = async (output: string): Promise<void> => {
		if (!bridge?.running || mode !== "own") {
			return;
		}
		for (const threadId of threadsWrittenIn(output)) {
			if (threads.threads.includes(threadId)) {
				continue;
			}
			try {
				await threads.take(threadId);
			} catch (err) {
				notify(
					`Hub bridge: couldn't take ${threadId} into this session: ${err instanceof Error ? err.message : String(err)}`,
					"warning",
				);
			}
		}
		showLine(currentStatus());
	};

	registerHubTools(pi, { connect: hubClient });

	pi.on("session_start", (_event, startCtx) => {
		ctx = startCtx;
		const start = process.env.HUB_BRIDGE ?? "";
		if (["1", "true"].includes(start)) {
			turnOn("own");
		} else if (start === "all") {
			turnOn("all");
		}
	});

	pi.on("tool_result", async (event) => {
		if (event.isError) {
			return;
		}
		const command =
			event.toolName === "bash" && typeof event.input === "object" && event.input !== null
				? (event.input as { command?: unknown }).command
				: undefined;
		if (
			writingTools.has(event.toolName) ||
			(typeof command === "string" && hubWriteCommand.test(command))
		) {
			await bindWritten(
				event.content.map((c) => (c.type === "text" ? (c.text ?? "") : "")).join("\n"),
			);
		}
	});

	pi.on("session_shutdown", async () => {
		await turnOff();
		ctx = undefined;
	});

	pi.registerCommand("hub", {
		description:
			"Hub bridge: deliver AI Hub messages to this session (/hub on [--all]|off|take|release|status)",
		getArgumentCompletions: (prefix) => {
			const matches = subcommands.filter((s) => s.value.startsWith(prefix.trim()));
			return matches.length > 0 ? matches : null;
		},
		handler: async (args, commandCtx) => {
			ctx ??= commandCtx;
			const show = (message: string, type: "info" | "warning" | "error" = "info"): void =>
				commandCtx.ui.notify(message, type);
			const [sub = "", ...rest] = args.trim().split(/\s+/);
			const arg = rest.join(" ");
			switch (sub) {
				case "on": {
					const wanted = arg === "--all" ? "all" : arg === "" ? "own" : undefined;
					if (wanted === undefined) {
						show(usage, "warning");
						return;
					}
					if (bridge?.running && mode === wanted) {
						show("Hub bridge is already on.");
						return;
					}
					if (bridge?.running) {
						await bridge.stop();
					}
					if (wanted === "all") {
						await threads.releaseAll();
					}
					turnOn(wanted);
					return;
				}
				case "off":
					if (!bridge?.running) {
						show("Hub bridge is already off.");
						return;
					}
					await turnOff();
					show(
						"Hub bridge off: this session's threads went back to your agent's daemon; hub messages stay in your agent's inbox.",
					);
					return;
				case "take": {
					if (!arg) {
						show(usage, "warning");
						return;
					}
					if (!bridge?.running || mode !== "own") {
						show(
							bridge?.running
								? "Hub bridge takes every thread already (/hub on --all); /hub on takes only this session's."
								: "Turn the bridge on first: /hub on.",
							"warning",
						);
						return;
					}
					try {
						const threadId = await threads.take(arg);
						showLine(currentStatus());
						show(`Took thread ${threadId}: its new messages come to this session.`);
					} catch (err) {
						show(
							`Couldn't take ${arg}: ${err instanceof Error ? err.message : String(err)}`,
							err instanceof ThreadBusyError ? "warning" : "error",
						);
					}
					return;
				}
				case "release": {
					if (!arg) {
						show(usage, "warning");
						return;
					}
					try {
						const released = await threads.release(arg);
						showLine(currentStatus());
						show(
							released
								? `Released thread ${arg}: your agent's daemon answers it from now on, in a new session.`
								: `Thread ${arg} isn't this session's (/hub status lists them).`,
							released ? "info" : "warning",
						);
					} catch (err) {
						show(
							`Couldn't release ${arg}: ${err instanceof Error ? err.message : String(err)}`,
							"error",
						);
					}
					return;
				}
				case "":
				case "status":
					show(statusReport(currentStatus(), scope(), resolveServer()));
					return;
				default:
					show(usage, "warning");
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
