import { describe, expect, it } from "vitest";
import { pickerPeople } from "../people-picker.mapper";

const people = [
	{ id: "usr_anna", handle: "anna", displayName: "Anna" },
	{ id: "usr_bob", handle: "bob", displayName: "Bob" },
	{ id: "usr_carla", handle: "carla", displayName: "Carla Bobson" },
];
const handles = (query: string, me: string | null = "usr_anna") =>
	pickerPeople(people, query, me).map((person) => person.handle);

describe("pickerPeople", () => {
	it("lists everyone and their agents, but not you, for an empty query", () => {
		expect(handles("")).toEqual(["anna/agent", "bob", "bob/agent", "carla", "carla/agent"]);
	});
	it("matches handles first, then names, in any case, with or without @", () => {
		expect(handles("@BOB")).toEqual(["bob", "bob/agent", "carla", "carla/agent"]);
	});
	it("finds nothing for a stranger", () => {
		expect(handles("zed")).toEqual([]);
	});
	it("labels an agent after its owner", () => {
		expect(pickerPeople(people, "bob/agent", null)[0]).toMatchObject({ kind: "agent" });
	});
});
