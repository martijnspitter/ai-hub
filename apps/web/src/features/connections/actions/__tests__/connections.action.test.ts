import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { withQuietFailure } from "@/core/commands/command";
import { ChangeConnectionDraftCommand } from "../../commands/change-connection-draft.command";
import { ChangeConnectionRevocationCommand } from "../../commands/change-connection-revocation.command";
import { CreateConnectionCommand } from "../../commands/create-connection.command";
import { GenerateWebhookSecretCommand } from "../../commands/generate-webhook-secret.command";
import { RevokeConnectionCommand } from "../../commands/revoke-connection.command";
import { connectionsActions } from "../connections.action";

const byId = (id: string) => connectionsActions.find((action) => action.id === id);

describe("connections actions", () => {
	it("composes for a known service only, in the view's scope", () => {
		expect(
			byId("connections.compose")?.command(contextOf({ scope: "s1", kind: "linear" })),
		).toEqual(ChangeConnectionDraftCommand({ scope: "s1", change: { kind: "linear" } }));
		expect(
			byId("connections.compose")?.command(contextOf({ scope: "s1", kind: "gitlab" })),
		).toBeNull();
		expect(byId("connections.compose")?.command(emptyActionContext)).toBeNull();
	});

	it("closes the dialog by dropping its draft, and generates a secret into it", () => {
		expect(byId("connections.cancelCompose")?.command(contextOf({ scope: "s1" }))).toEqual(
			ChangeConnectionDraftCommand({ scope: "s1", change: null }),
		);
		expect(byId("connections.generateSecret")?.command(contextOf({ scope: "s1" }))).toEqual(
			GenerateWebhookSecretCommand({ scope: "s1" }),
		);
	});

	it("connects with what the dialog holds, and a failure raises no notice: the dialog shows it", () => {
		const command = byId("connections.create")?.command(
			contextOf({
				kind: "linear",
				apiKey: "example-api-key-0123",
				webhookSecret: "example-webhook-secret-0123456789",
			}),
		);
		expect(command).toEqual(
			withQuietFailure(
				CreateConnectionCommand({
					kind: "linear",
					appId: "",
					installationId: "",
					privateKey: "",
					apiKey: "example-api-key-0123",
					webhookSecret: "example-webhook-secret-0123456789",
				}),
			),
		);
		expect(command?.meta.quietFailure).toBe(true);
		expect(byId("connections.create")?.command(emptyActionContext)).toBeNull();
	});

	it("asks before it revokes, and revokes by id once confirmed", () => {
		expect(
			byId("connections.askRevoke")?.command(
				contextOf({ scope: "s1", id: "con_gh", kind: "github" }),
			),
		).toEqual(
			ChangeConnectionRevocationCommand({
				scope: "s1",
				revocation: { id: "con_gh", kind: "github" },
			}),
		);
		expect(byId("connections.cancelRevoke")?.command(contextOf({ scope: "s1" }))).toEqual(
			ChangeConnectionRevocationCommand({ scope: "s1", revocation: null }),
		);
		expect(byId("connections.revoke")?.command(contextOf({ id: "con_gh" }))).toEqual(
			RevokeConnectionCommand({ id: "con_gh" }),
		);
	});
});
