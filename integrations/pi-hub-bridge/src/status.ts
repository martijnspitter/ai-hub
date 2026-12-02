import type { BridgeState, BridgeStatus } from "./bridge.ts";

// What `/hub status` and the footer indicator say.

/** Which threads the bridge takes (#83): this session's own, or every thread (`/hub on --all`). */
export interface SessionScope {
	mode: "own" | "all";
	/** This session's threads. */
	threads: string[];
	/** Threads with items nobody has taken on yet outside this session (own mode), once known. */
	waiting: number | undefined;
}

/** The footer text, or undefined to clear it when the bridge is off. */
export function statusLine(status: BridgeStatus, scope: SessionScope): string | undefined {
	switch (status.state) {
		case "off":
			return undefined;
		case "connecting":
			return "hub: connecting…";
		case "listening": {
			const agent = status.me ? `@${status.me.acting_as.handle}, ` : "";
			if (scope.mode === "all") {
				return `hub: on, every thread (${agent}${status.delivered} delivered)`;
			}
			const waiting = scope.waiting ? `; ${scope.waiting} wait elsewhere` : "";
			return `hub: on (${agent}${plural(scope.threads.length, "thread")} here, ${status.delivered} delivered${waiting})`;
		}
		case "no_agent_token":
			return "hub: needs an agent token (/hub status)";
		case "unreachable":
			return "hub: unreachable, retrying";
		case "failing":
			return "hub: error, retrying (/hub status)";
	}
}

export function statusReport(status: BridgeStatus, scope: SessionScope, server: string): string {
	const lines = [`Hub bridge: ${stateLabel[status.state]}`, `Server: ${status.server ?? server}`];
	if (status.me) {
		const { acting_as: agent, user: owner } = status.me;
		lines.push(
			`Acting as: ${agent.display_name} (@${agent.handle}), owner ${owner.display_name} (@${owner.handle})`,
		);
	}
	if (status.state !== "off") {
		lines.push(...scopeLines(scope));
	}
	lines.push(`Delivered: ${status.delivered}`);
	if (status.problem) {
		const retry =
			status.retryInMs === undefined ? "" : ` (retrying in ${Math.ceil(status.retryInMs / 1000)}s)`;
		lines.push(`Problem: ${status.problem}${retry}`);
	}
	if (status.state === "off") {
		lines.push(
			"Turn it on with /hub on (this session's threads) or /hub on --all (every thread), or start pi with HUB_BRIDGE=1 (or HUB_BRIDGE=all).",
		);
	}
	return lines.join("\n");
}

function scopeLines(scope: SessionScope): string[] {
	if (scope.mode === "all") {
		return ["Threads: every thread (/hub on --all)"];
	}
	const lines = [
		scope.threads.length > 0
			? `Threads: this session's only: ${scope.threads.join(", ")}`
			: "Threads: this session's only, none yet (reply in a thread, or /hub take <thread>)",
	];
	if (scope.waiting) {
		lines.push(
			`Waiting outside this session: ${plural(scope.waiting, "thread")}, for your agent's daemon (hub daemon). No daemon running? /hub on --all takes them here.`,
		);
	}
	return lines;
}

function plural(n: number, noun: string): string {
	return `${n} ${noun}${n === 1 ? "" : "s"}`;
}

const stateLabel: Record<BridgeState, string> = {
	off: "off",
	connecting: "on (connecting)",
	listening: "on (listening)",
	no_agent_token: "on, but it has no agent token",
	unreachable: "on, but the hub is unreachable",
	failing: "on, but requests fail",
};
