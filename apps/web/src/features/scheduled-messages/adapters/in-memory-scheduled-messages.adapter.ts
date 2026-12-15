import { HubApiProblem } from "@/core/adapters/hub-api.adapter";
import type { ScheduledMessage } from "../types/scheduled-message.types";
import type { IScheduledMessagesAdapter } from "./scheduled-messages.adapter";

/** The hub's limits (#309): at least a minute ahead, at most 30 days, 50 pending per author. */
const MIN_AHEAD_MS = 60_000;
const MAX_AHEAD_MS = 30 * 24 * 3_600_000;
const MAX_PENDING = 50;

function refuse(code: string, title: string, hint: string): never {
	throw new HubApiProblem({ type: "about:blank", title, status: 422, code, hint });
}

/** The time the hub would accept: the same checks, so the picker's messages can be tried against them. */
function checkTime(sendAt: string, now: number): void {
	const at = Date.parse(sendAt);
	if (Number.isNaN(at) || at - now < MIN_AHEAD_MS) {
		refuse("schedule_too_soon", "Too soon", "Pick a time at least a minute from now.");
	}
	if (at - now > MAX_AHEAD_MS) {
		refuse("schedule_too_far", "Too far ahead", "Pick a time within the next 30 days.");
	}
}

/**
 * The stand-in until the hub's API is wired (#309): scheduled messages live in this browser tab, keep the hub's limits
 * and are never posted. `clock` is injectable for tests.
 */
export function createInMemoryScheduledMessagesAdapter(
	clock: () => number = Date.now,
): IScheduledMessagesAdapter {
	const held = new Map<string, ScheduledMessage>();
	let next = 0;
	const find = (id: string): ScheduledMessage => {
		const found = held.get(id);
		if (!found) {
			refuse("scheduled_message_not_found", "Not found", "It was already sent or cancelled.");
		}
		return found;
	};
	return {
		async list() {
			return [...held.values()];
		},
		async schedule(input) {
			checkTime(input.sendAt, clock());
			if (held.size >= MAX_PENDING) {
				refuse("schedule_limit", "Too many scheduled messages", "Cancel or send one first.");
			}
			next += 1;
			const created: ScheduledMessage = {
				id: `sch_local_${next}`,
				target: input.target,
				body: input.body,
				sendAt: input.sendAt,
				state: "pending",
			};
			held.set(created.id, created);
			return created;
		},
		async edit(input) {
			const current = find(input.id);
			if (input.sendAt !== undefined) {
				checkTime(input.sendAt, clock());
			}
			const edited: ScheduledMessage = {
				...current,
				body: input.body ?? current.body,
				sendAt: input.sendAt ?? current.sendAt,
			};
			held.set(edited.id, edited);
			return edited;
		},
		async cancel(id) {
			find(id);
			held.delete(id);
		},
		async sendNow(id) {
			find(id);
			held.delete(id);
		},
	};
}
