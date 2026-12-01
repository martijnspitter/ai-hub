import type { BridgeState, BridgeStatus } from "./bridge.ts";

// What `/hub status` and the footer indicator say.

/** The footer text, or undefined to clear it when the bridge is off. */
export function statusLine(status: BridgeStatus): string | undefined {
	switch (status.state) {
		case "off":
			return undefined;
		case "connecting":
			return "hub: connecting…";
		case "listening":
			return `hub: on (${status.me ? `@${status.me.acting_as.handle}, ` : ""}${status.delivered} delivered)`;
		case "not_signed_in":
			return "hub: not signed in (hub login)";
		case "unreachable":
			return "hub: unreachable, retrying";
		case "failing":
			return "hub: error, retrying (/hub status)";
	}
}

export function statusReport(status: BridgeStatus, server: string): string {
	const lines = [`Hub bridge: ${stateLabel[status.state]}`, `Server: ${status.server ?? server}`];
	if (status.me) {
		const { acting_as: agent, user: owner } = status.me;
		lines.push(
			`Acting as: ${agent.display_name} (@${agent.handle}), owner ${owner.display_name} (@${owner.handle})`,
		);
	}
	lines.push(`Delivered: ${status.delivered}`);
	if (status.problem) {
		const retry =
			status.retryInMs === undefined ? "" : ` (retrying in ${Math.ceil(status.retryInMs / 1000)}s)`;
		lines.push(`Problem: ${status.problem}${retry}`);
	}
	if (status.state === "off") {
		lines.push("Turn it on with /hub on, or start pi with HUB_BRIDGE=1.");
	}
	return lines.join("\n");
}

const stateLabel: Record<BridgeState, string> = {
	off: "off",
	connecting: "on (connecting)",
	listening: "on (listening)",
	not_signed_in: "on, but not signed in",
	unreachable: "on, but the hub is unreachable",
	failing: "on, but requests fail",
};
