import { describe, expect, it } from "vitest";
import type { SwarmChannel, SwarmSettings } from "../../types/swarms.types";
import {
	foldedBrief,
	parseMaxSubAgents,
	swarmSettingsChange,
	swarmSettingsForm,
	swarmSettingsProblem,
	swarmSubAgentsViewModel,
} from "../swarms.mapper";

const settings: SwarmSettings = {
	model: "opus",
	subAgentModel: "",
	maxSubAgents: 0,
	hubMaxSubAgents: 4,
};

describe("swarmSubAgentsViewModel", () => {
	it("shows each sub-agent with its state and the messages of its thread", () => {
		const channel: SwarmChannel = {
			swarm: {
				id: "swm_1",
				title: "Migrate tests",
				working: true,
				subAgents: [
					{
						number: 1,
						label: "Anna's agent › sub-agent 1",
						threadId: "msg_1",
						brief: "Port the invoices",
						state: "running",
						reason: null,
					},
					{
						number: 2,
						label: "Anna's agent › sub-agent 2",
						threadId: "msg_2",
						brief: "Port the receipts",
						state: "failed",
						reason: "refused",
					},
				],
			},
			threads: {
				msg_1: [
					{
						id: "msg_1",
						authorName: "Anna's agent",
						body: "Port the invoices",
						createdAt: "2026-12-01T10:00:00Z",
						deleted: false,
					},
					{
						id: "msg_3",
						authorName: "Anna's agent",
						body: "secret",
						createdAt: "2026-12-01T10:05:00Z",
						deleted: true,
					},
				],
			},
		};
		const [one, two] = swarmSubAgentsViewModel(channel);
		expect(one).toMatchObject({
			key: "swm_1/1",
			stateLabel: "running",
			tone: "accent",
			reason: null,
		});
		expect(one?.messages.map((m) => [m.author, m.body])).toEqual([
			["Anna's agent", "Port the invoices"],
			["Anna's agent", "(deleted)"],
		]);
		expect(two).toMatchObject({
			stateLabel: "failed",
			tone: "danger",
			reason: "refused",
			messages: [],
		});
	});
});

describe("foldedBrief", () => {
	it("folds a brief of several lines to its first line", () => {
		expect(foldedBrief("# Port the invoices\n\nUse the new client.\nDone when green.")).toEqual({
			firstLine: "Port the invoices",
		});
	});
	it("leaves a one-line brief alone", () => {
		expect(foldedBrief("Port the invoices\n")).toBeNull();
	});
});

describe("the swarm settings form", () => {
	it("shows what was typed, else what the settings say; no limit shows empty", () => {
		expect(swarmSettingsForm(settings, null)).toEqual({
			model: "opus",
			subAgentModel: "",
			maxSubAgents: "",
		});
		expect(swarmSettingsForm({ ...settings, maxSubAgents: 2 }, { model: "sonnet" })).toEqual({
			model: "sonnet",
			subAgentModel: "",
			maxSubAgents: "2",
		});
	});

	it("parses the limit: empty is the hub's, anything but a whole number is invalid", () => {
		expect(parseMaxSubAgents(" ")).toBe(0);
		expect(parseMaxSubAgents("3")).toBe(3);
		expect(parseMaxSubAgents("-1")).toBeNaN();
		expect(parseMaxSubAgents("two")).toBeNaN();
	});

	it("changes only what differs from the settings", () => {
		expect(swarmSettingsChange(settings, null)).toEqual({});
		expect(swarmSettingsChange(settings, { model: " opus " })).toEqual({});
		expect(
			swarmSettingsChange(settings, { model: "", subAgentModel: "sonnet", maxSubAgents: "3" }),
		).toEqual({
			model: "",
			subAgentModel: "sonnet",
			maxSubAgents: 3,
		});
		expect(swarmSettingsChange({ ...settings, maxSubAgents: 2 }, { maxSubAgents: "" })).toEqual({
			maxSubAgents: 0,
		});
	});

	it("refuses a limit above the hub's or not a number", () => {
		expect(swarmSettingsProblem(settings, { maxSubAgents: "4" })).toBeNull();
		expect(swarmSettingsProblem(settings, { maxSubAgents: "" })).toBeNull();
		expect(swarmSettingsProblem(settings, { maxSubAgents: "5" })).toContain("1 to 4");
		expect(swarmSettingsProblem(settings, { maxSubAgents: "x" })).toContain("1 to 4");
	});
});
