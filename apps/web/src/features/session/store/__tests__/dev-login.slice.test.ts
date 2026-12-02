import { describe, expect, it } from "vitest";
import { viewScopeEnded } from "@/core/store/view-scope";
import { devLoginChanged, devLoginReducer, selectDevLogin } from "../dev-login.slice";

const formOf = (state: ReturnType<typeof devLoginReducer>, scope: string) =>
	selectDevLogin({ devLogin: state }, scope);

describe("devLogin slice", () => {
	it("starts empty", () => {
		expect(formOf(devLoginReducer(undefined, { type: "init" }), "s1")).toEqual({
			email: "",
			displayName: "",
		});
	});

	it("keeps what is typed, per form", () => {
		let state = devLoginReducer(
			undefined,
			devLoginChanged({ scope: "s1", change: { email: "anna@acme.test" } }),
		);
		state = devLoginReducer(
			state,
			devLoginChanged({ scope: "s1", change: { displayName: "Anna" } }),
		);

		expect(formOf(state, "s1")).toEqual({ email: "anna@acme.test", displayName: "Anna" });
		expect(formOf(state, "s2")).toEqual({ email: "", displayName: "" });
	});

	it("forgets a form when its view scope ends", () => {
		let state = devLoginReducer(
			undefined,
			devLoginChanged({ scope: "s1", change: { email: "anna@acme.test" } }),
		);
		state = devLoginReducer(state, viewScopeEnded("s1"));

		expect(formOf(state, "s1")).toEqual({ email: "", displayName: "" });
	});
});
