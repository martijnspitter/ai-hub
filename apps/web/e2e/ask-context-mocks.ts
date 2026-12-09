// An agent's ask with everything it hands over (#609, #621), as an inbox item and as an approval card, for the specs of
// the expandable ask card (ask-context.spec.ts, narrow.spec.ts).

import type { Page, Request } from "@playwright/test";
import type { components } from "../src/shared/api/schema.gen";
import { anna, annasAgent, message } from "./hub-mocks";

type InboxItem = components["schemas"]["InboxItem"];
type Ask = components["schemas"]["Ask"];
type Card = components["schemas"]["Card"];

export const contextQuestion = {
	...message(
		"msg_db",
		"msg_db",
		annasAgent,
		"Which datastore for the new audit log?",
		"2026-12-01T10:31:00Z",
	),
	channel_id: "spc_dev",
};

export const contextText = [
	"The audit log grows by about 2 GB a month and is read once a quarter.",
	"",
	"```mermaid",
	"sequenceDiagram",
	"  Service->>Store: append(entry)",
	"  Store-->>Service: ok",
	"```",
	"",
	"```go",
	"store.Append(ctx, entry)",
	"```",
].join("\n");

export const contextAsk: Ask = {
	id: "ask_db",
	kind: "choice",
	state: "open",
	question: contextQuestion.body,
	options: ["Postgres", "SQLite"],
	asked_by: annasAgent,
	asked_for: [anna],
	message_id: contextQuestion.id,
	thread_id: contextQuestion.thread_id,
	channel_id: contextQuestion.channel_id,
	expires_at: null,
	answer: null,
	answered_at: null,
	irreversible: false,
	context: contextText,
	analyses: [
		{ option: "Postgres", analysis: "**Pros:** nothing new to run. **Cons:** a bigger table." },
		{ option: "SQLite", analysis: "**Pros:** one file. **Cons:** a second datastore to back up." },
	],
	recommendation: "Postgres: it is what we already operate, and the move back is a migration.",
	no_code_reason: null,
	created_at: contextQuestion.created_at,
};

export const contextItem = (ask: Ask = contextAsk): InboxItem => ({
	id: "inb_db",
	kind: "ask",
	state: "pending",
	recipient: anna,
	message_id: contextQuestion.id,
	thread_id: contextQuestion.thread_id,
	channel_id: contextQuestion.channel_id,
	message: contextQuestion,
	ask,
	created_at: contextQuestion.created_at,
	updated_at: contextQuestion.created_at,
});

/** The approval card the hub puts on the question message of `contextAsk`. */
export const contextCard: Card = {
	type: "approval",
	version: 1,
	data: {
		ask_id: contextAsk.id,
		kind: "choice",
		state: "open",
		asked_by: {
			id: annasAgent.id,
			handle: annasAgent.handle,
			display_name: annasAgent.display_name,
		},
		asked_for: [{ id: anna.id, handle: anna.handle, display_name: anna.display_name }],
		options: [{ answer: "Postgres" }, { answer: "SQLite" }],
	},
	text: "Approval · open",
} as Card;

/**
 * Answers `GET /v1/asks/{id}` (get_ask) with the ask, or with a 404 (an ask you may not read); counts the reads.
 * Later mocks win.
 */
export async function mockGetAsk(page: Page, ask: Ask | "not_found") {
	const requests: Request[] = [];
	await page.route(
		(url) => /^\/v1\/asks\/[^/]+$/.test(url.pathname),
		(route) => {
			requests.push(route.request());
			return ask === "not_found"
				? route.fulfill({
						status: 404,
						contentType: "application/problem+json",
						json: {
							type: "about:blank",
							title: "Not found",
							status: 404,
							code: "not_found",
							detail: "No such ask.",
							hint: "Check the id.",
						},
					})
				: route.fulfill({ json: ask });
		},
	);
	return requests;
}
