import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";
import { ChangeNewThreadCommand } from "../../commands/change-new-thread.command";
import { newThreadActions } from "../new-thread.action";

const [open, chooseRepo, setRepo] = newThreadActions;

describe("newThread.open", () => {
	it("is `C` while a channel is on screen", () => {
		expect(open).toMatchObject({ where: "channel", keybinding: "c" });
	});

	it("opens the form of the channel", () => {
		expect(open?.command(contextOf({ channelName: "dev" }))).toEqual(
			ChangeNewThreadCommand({ channel: "dev", change: { open: true } }),
		);
	});

	it("opens it in `Run a command`, with the command and its arguments filled in", () => {
		expect(
			open?.command(
				contextOf({
					channelName: "dev",
					extensionId: "hub",
					commandId: "review",
					"arg.pr": "acme/web-app#812",
				}),
			),
		).toEqual(
			ChangeNewThreadCommand({
				channel: "dev",
				change: {
					open: true,
					mode: "command",
					extensionId: "hub",
					commandId: "review",
					values: { pr: "acme/web-app#812" },
					refusal: null,
					tried: false,
				},
			}),
		);
	});

	it("is not available without a channel", () => {
		expect(open?.command(emptyActionContext)).toBeNull();
	});
});

describe("newThread.chooseRepo", () => {
	it("opens the repo picker the composer's chip opens, while the form is on screen", () => {
		expect(chooseRepo).toMatchObject({ where: "new-thread" });
		expect(chooseRepo?.command(contextOf({ newThreadChannel: "dev" }))).toEqual(
			OpenCommandViewCommand({ view: "repos.composer" }),
		);
		expect(chooseRepo?.command(emptyActionContext)).toBeNull();
	});
});

describe("newThread.setRepo", () => {
	it("puts the repo picked in the form of the channel, and brings the form back", () => {
		expect(
			setRepo?.command(contextOf({ channelName: "dev", repo: "github.com/acme/api" })),
		).toEqual(
			ChangeNewThreadCommand({
				channel: "dev",
				change: { repo: "github.com/acme/api", open: true, refusal: null },
			}),
		);
		expect(setRepo?.command(contextOf({ repo: "github.com/acme/api" }))).toBeNull();
	});
});
