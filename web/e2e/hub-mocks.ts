// Hub API mocks for Playwright, typed from the generated spec types so they can't drift from api/openapi.yaml.
// The app runs against `vite preview`; every /v1 request in a test is answered here.
import type { Page } from "@playwright/test";
import type { HubEvent } from "../src/core/types/hub-event.types";
import type { components } from "../src/shared/api/schema.gen";

type ServerInfo = components["schemas"]["ServerInfo"];
type Problem = components["schemas"]["Problem"];

/** The `get_server_info` example from api/openapi.yaml. */
export const serverInfoExample: ServerInfo = {
	version: "0.1.0",
	api_version: "0.1.0",
	instance_id: "6ad4d4d7-7101-4405-b822-8604a387dd78",
	dev: true,
};

export type InfoResponse = ServerInfo | { problem: Problem } | "unreachable";

/** Answers `GET /v1/info` with the given responses in order; the last one repeats. */
export async function mockServerInfo(page: Page, ...responses: InfoResponse[]) {
	const queue = [...responses];
	await page.route("**/v1/info", (route) => {
		const next = (queue.length > 1 ? queue.shift() : queue[0]) ?? serverInfoExample;
		if (next === "unreachable") {
			return route.abort("connectionrefused");
		}
		if ("problem" in next) {
			return route.fulfill({
				status: next.problem.status,
				contentType: "application/problem+json",
				body: JSON.stringify(next.problem),
			});
		}
		return route.fulfill({ json: next });
	});
}

/**
 * Answers `GET /v1/events` with one SSE response carrying `events` as the hub frames them (`id:` = seq, `event:` =
 * type, `data:` = Event JSON, `: heartbeat` comments). The long `retry` keeps the browser from reconnecting during
 * the test after the mocked response ends.
 */
export async function mockEventStream(page: Page, events: readonly HubEvent[] = []) {
	await page.route("**/v1/events*", (route) =>
		route.fulfill({
			status: 200,
			headers: { "Content-Type": "text/event-stream", "Cache-Control": "no-cache" },
			body: [
				"retry: 600000\n\n: heartbeat\n\n",
				...events.map(
					(event) => `id: ${event.seq}\nevent: ${event.type}\ndata: ${JSON.stringify(event)}\n\n`,
				),
			].join(""),
		}),
	);
}

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;

export function hubEvent(
	seq: number,
	type: string,
	subject: string,
	payload: HubEvent["payload"],
): HubEvent {
	return {
		seq,
		id: `evt_${seq}`,
		type,
		occurred_at: "2026-12-01T10:00:00Z",
		actor: anna,
		via: { harness: "claude-code", label: "#15 web skeleton" },
		subject,
		payload,
	};
}

export function channelCreated(seq: number, name: string, topic?: string): HubEvent {
	const spaceId = `spc_${name}`;
	return hubEvent(seq, "channel.created", `space:${spaceId}`, {
		space_id: spaceId,
		name,
		created_by: anna.id,
		...(topic ? { topic } : {}),
	});
}
