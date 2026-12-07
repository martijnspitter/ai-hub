import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import { peopleReducer, selectPeople } from "../people.slice";
import { peopleLoaded } from "../snapshots";

const anna = { id: "usr_anna", handle: "anna", displayName: "Anna" };
const bob = { id: "usr_bob", handle: "bob", displayName: "Bob" };

function joined(seq: number, person: typeof anna): HubEvent {
	return {
		seq,
		id: `evt_${seq}`,
		type: "user.joined",
		occurred_at: "2026-12-01T10:00:00Z",
		actor: { type: "user", id: person.id, handle: person.handle, display_name: person.displayName },
		subject: `user:${person.id}`,
		payload: {
			user_id: person.id,
			handle: person.handle,
			email: `${person.handle}@acme.test`,
			display_name: person.displayName,
			role: "member",
		},
	};
}

const people = (...actions: Parameters<typeof peopleReducer>[1][]) =>
	selectPeople({
		people: actions.reduce(peopleReducer, peopleReducer(undefined, { type: "init" })),
	});

describe("people slice", () => {
	it("adds people who join while the app is open, once", () => {
		expect(people(peopleLoaded([anna]), eventsReceived([joined(1, bob), joined(2, bob)]))).toEqual([
			anna,
			bob,
		]);
	});

	it("keeps someone who joined before an older list_users answer arrived", () => {
		expect(people(eventsReceived([joined(1, bob)]), peopleLoaded([anna]))).toEqual([anna, bob]);
		expect(people(eventsReceived([joined(1, bob)]), peopleLoaded([anna, bob]))).toEqual([
			anna,
			bob,
		]);
	});

	it("resets on sign-out", () => {
		expect(people(peopleLoaded([anna]), signedOut())).toEqual([]);
	});
});

describe("people slice names (#402)", () => {
	it("renames a person on user.profile_updated", () => {
		const renamed: HubEvent = {
			...joined(3, bob),
			type: "user.profile_updated",
			payload: { user_id: bob.id, display_name: "Robert" },
		};
		expect(people(peopleLoaded([anna, bob]), eventsReceived([renamed]))).toEqual([
			anna,
			{ ...bob, displayName: "Robert" },
		]);
	});
});
