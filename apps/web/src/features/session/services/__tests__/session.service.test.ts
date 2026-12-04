import { describe, expect, it } from "vitest";
import type { AnyCommand, CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { ChangeDevLoginCommand } from "../../commands/change-dev-login.command";
import { GetBootstrapCommand } from "../../commands/get-bootstrap.command";
import { ListLoginProvidersCommand } from "../../commands/list-login-providers.command";
import { TakeLoginErrorCommand } from "../../commands/take-login-error.command";
import { SessionService } from "../session.service";

function busAnswering(answer: (command: AnyCommand) => CommandResult<unknown>) {
	const executed: AnyCommand[] = [];
	const bus: ICommandBus = {
		execute: async (command) => {
			executed.push(command);
			return answer(command) as never;
		},
	};
	return { bus, executed };
}

describe("SessionService", () => {
	it("restores the session with GetBootstrapCommand", async () => {
		const { bus, executed } = busAnswering(() => ({ ok: true, value: true }));

		await expect(new SessionService(bus).restore()).resolves.toEqual({ ok: true, value: true });
		expect(executed).toEqual([GetBootstrapCommand()]);
	});

	it("loads the login options: the error the hub sent back, then the providers", async () => {
		const providers = [{ id: "google", name: "Google" }];
		const { bus, executed } = busAnswering((command) =>
			command.type === "list_login_providers"
				? { ok: true, value: providers }
				: { ok: true, value: null },
		);

		await expect(new SessionService(bus).loadLoginOptions()).resolves.toEqual({
			ok: true,
			value: providers,
		});
		expect(executed).toEqual([TakeLoginErrorCommand(), ListLoginProvidersCommand()]);
	});

	it("changes the dev login form with ChangeDevLoginCommand", async () => {
		const { bus, executed } = busAnswering(() => ({ ok: true, value: undefined }));

		await new SessionService(bus).changeDevLogin("s1", { email: "anna@acme.test" });

		expect(executed).toEqual([
			ChangeDevLoginCommand({ scope: "s1", change: { email: "anna@acme.test" } }),
		]);
	});
});
