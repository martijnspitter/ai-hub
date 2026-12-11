import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { OrgMember } from "../../types/members.types";
import {
	memberConfirmationChanged,
	membersLoaded,
	membersReducer,
	selectMemberConfirmation,
	selectMembers,
} from "../members.slice";

const anna: OrgMember = {
	id: "usr_anna",
	handle: "anna",
	displayName: "Anna",
	email: "anna@acme.test",
	role: "admin",
	deactivatedAt: null,
	createdAt: "2026-12-01T10:00:00Z",
};
const bob: OrgMember = {
	...anna,
	id: "usr_bob",
	handle: "bob",
	displayName: "Bob",
	email: "bob@acme.test",
	role: "member",
};

let seq = 0;
const actor = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const event = (
	type: string,
	payload: HubEvent["payload"],
	at = "2026-12-10T09:00:00Z",
): HubEvent => ({
	seq: ++seq,
	id: `evt_${seq}`,
	type,
	occurred_at: at,
	actor,
	subject: "user:usr_bob",
	payload,
});
const joined = (member: OrgMember) =>
	event("user.joined", {
		user_id: member.id,
		handle: member.handle,
		email: member.email,
		display_name: member.displayName,
		role: member.role,
		provider: "dev",
		subject: member.id,
	});
const roleChanged = (id: string, role: string) => event("user.role_changed", { user_id: id, role });
const deactivated = (id: string, at?: string) => event("user.deactivated", { user_id: id }, at);
const reactivated = (id: string) => event("user.reactivated", { user_id: id });

const start = () => membersReducer(undefined, { type: "init" });
const loaded = () => membersReducer(start(), membersLoaded([anna, bob]));
const read = (state: ReturnType<typeof start>) => selectMembers({ members: state });
const find = (state: ReturnType<typeof start>, id: string) =>
	read(state)?.find((member) => member.id === id);

describe("members slice", () => {
	it("starts unread, keeps what was read and forgets it on sign out", () => {
		expect(read(start())).toBeNull();
		expect(read(loaded())).toEqual([anna, bob]);
		expect(read(membersReducer(loaded(), signedOut()))).toBeNull();
	});

	it("follows user.role_changed in both directions", () => {
		let state = membersReducer(loaded(), eventsReceived([roleChanged("usr_bob", "admin")]));
		expect(find(state, "usr_bob")?.role).toBe("admin");
		state = membersReducer(state, eventsReceived([roleChanged("usr_bob", "member")]));
		expect(find(state, "usr_bob")?.role).toBe("member");
	});

	it("follows user.deactivated (with its date) and user.reactivated", () => {
		let state = membersReducer(
			loaded(),
			eventsReceived([deactivated("usr_bob", "2026-12-10T12:00:00Z")]),
		);
		expect(find(state, "usr_bob")?.deactivatedAt).toBe("2026-12-10T12:00:00Z");
		state = membersReducer(state, eventsReceived([reactivated("usr_bob")]));
		expect(find(state, "usr_bob")?.deactivatedAt).toBeNull();
	});

	it("adds a person who joins, once", () => {
		const cleo: OrgMember = { ...bob, id: "usr_cleo", handle: "cleo", displayName: "Cleo" };
		let state = membersReducer(loaded(), eventsReceived([joined(cleo)]));
		expect(read(state)?.map((member) => member.id)).toEqual(["usr_anna", "usr_bob", "usr_cleo"]);
		state = membersReducer(state, eventsReceived([joined(cleo)]));
		expect(read(state)).toHaveLength(3);
	});

	it("follows a rename", () => {
		const state = membersReducer(
			loaded(),
			eventsReceived([
				event("user.profile_updated", { user_id: "usr_bob", display_name: "Robert" }),
			]),
		);
		expect(find(state, "usr_bob")?.displayName).toBe("Robert");
	});

	it("keeps what events said when an older snapshot arrives after them", () => {
		const cleo: OrgMember = { ...bob, id: "usr_cleo", handle: "cleo", displayName: "Cleo" };
		let state = membersReducer(
			start(),
			eventsReceived([deactivated("usr_bob"), roleChanged("usr_anna", "member"), joined(cleo)]),
		);
		expect(read(state)).toBeNull();
		state = membersReducer(state, membersLoaded([anna, bob]));
		expect(find(state, "usr_bob")?.deactivatedAt).toBe("2026-12-10T09:00:00Z");
		expect(find(state, "usr_anna")?.role).toBe("member");
		expect(find(state, "usr_cleo")?.displayName).toBe("Cleo");
		expect(read(state)).toHaveLength(3);
	});

	it("lets a later event undo an earlier one, newest first", () => {
		const state = membersReducer(
			start(),
			eventsReceived([deactivated("usr_bob"), reactivated("usr_bob")]),
		);
		expect(
			find(membersReducer(state, membersLoaded([anna, bob])), "usr_bob")?.deactivatedAt,
		).toBeNull();
	});

	it("ignores events about people it doesn't know", () => {
		const state = membersReducer(loaded(), eventsReceived([roleChanged("usr_zed", "admin")]));
		expect(read(state)).toEqual([anna, bob]);
	});

	it("holds a confirmation by view scope and drops it with the scope", () => {
		const confirmation = { kind: "deactivate", id: "usr_bob", name: "Bob" } as const;
		let state = membersReducer(start(), memberConfirmationChanged({ scope: "s1", confirmation }));
		expect(selectMemberConfirmation({ members: state }, "s1")).toEqual(confirmation);
		expect(selectMemberConfirmation({ members: state }, "s2")).toBeNull();
		state = membersReducer(state, viewScopeEnded("s1"));
		expect(selectMemberConfirmation({ members: state }, "s1")).toBeNull();
		state = membersReducer(
			membersReducer(state, memberConfirmationChanged({ scope: "s1", confirmation })),
			memberConfirmationChanged({ scope: "s1", confirmation: null }),
		);
		expect(selectMemberConfirmation({ members: state }, "s1")).toBeNull();
	});
});
