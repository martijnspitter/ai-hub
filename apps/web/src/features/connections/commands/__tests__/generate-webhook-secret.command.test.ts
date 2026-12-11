import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { IConnectionInputAdapter } from "../../adapters/connection-input.adapter";
import { connectionDraftChanged } from "../../store/connections.slice";
import {
	createGenerateWebhookSecretHandler,
	GenerateWebhookSecretCommand,
} from "../generate-webhook-secret.command";

describe("GenerateWebhookSecretCommand handler", () => {
	it("asks the adapter for a secret and dispatches it into the draft exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const input: IConnectionInputAdapter = {
			readTextFile: () => Promise.reject(new Error("unused")),
			generateSecret: () => "example-generated-secret-0123456789",
		};
		await createGenerateWebhookSecretHandler(input)(GenerateWebhookSecretCommand({ scope: "s1" }), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(dispatched).toEqual([
			connectionDraftChanged({
				scope: "s1",
				change: { webhookSecret: "example-generated-secret-0123456789" },
			}),
		]);
	});
});
