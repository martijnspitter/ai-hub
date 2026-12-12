import { isTranslationKey, translate } from "@/core/i18n/translate";
import {
	type ConnectionCardViewModel,
	type ConnectionDialogViewModel,
	type ConnectionDraft,
	type ConnectionErrorTarget,
	type ConnectionFailure,
	type ConnectionField,
	type ConnectionFieldViewModel,
	type ConnectionHealthViewModel,
	type ConnectionHistoryViewModel,
	type ConnectionKind,
	type ConnectionMessage,
	type ConnectionRevocation,
	connectionKinds,
	type OrgConnection,
} from "../types/connections.types";

const dayFormat = new Intl.DateTimeFormat("en-US", {
	year: "numeric",
	month: "short",
	day: "numeric",
	timeZone: "UTC",
});

const day = (timestamp: string) => dayFormat.format(new Date(timestamp));

/** The field of the Connect dialog a problem is about; everything else is about the form. */
const errorTargets: Readonly<Record<string, ConnectionField>> = {
	invalid_private_key: "privateKey",
	invalid_github_app: "appId",
	invalid_api_key: "apiKey",
	invalid_webhook_secret: "webhookSecret",
};

/** Where a problem the hub answered a Connect with is shown. */
export function errorTargetOf(code: string): ConnectionErrorTarget {
	return errorTargets[code] ?? "form";
}

/** A problem as the dialog says it: our copy for the codes we know, the hub's title otherwise, and always the hub's hint. */
export function toConnectionMessage(failure: ConnectionFailure): ConnectionMessage {
	const key = `problem.${failure.code}`;
	return {
		message: isTranslationKey(key) ? translate(key) : failure.title,
		hint: failure.hint,
	};
}

function isConnectionKind(value: string): value is ConnectionKind {
	return (connectionKinds as readonly string[]).includes(value);
}

function serviceName(kind: ConnectionKind): string {
	return translate(`connections.${kind}.title`);
}

function connectedLine(connection: OrgConnection): string {
	const when = day(connection.createdAt);
	return connection.createdBy.name
		? translate("connections.connectedBy", { who: connection.createdBy.name, when })
		: translate("connections.connectedOn", { when });
}

function historyEntry(connection: OrgConnection): ConnectionHistoryViewModel {
	const revokedAt = connection.revokedAt ?? connection.createdAt;
	const when = day(revokedAt);
	const who = connection.revokedBy?.name;
	return {
		id: connection.id,
		text: who
			? translate("connections.revokedBy", { who, when })
			: translate("connections.revokedOn", { when }),
		connected: connectedLine(connection),
		revokedAt,
	};
}

function factsOf(connection: OrgConnection, kind: ConnectionKind) {
	return kind === "github"
		? [
				{ label: translate("connections.github.appId"), value: String(connection.appId) },
				{
					label: translate("connections.github.installationId"),
					value: String(connection.installationId),
				},
			]
		: [
				{
					label: translate("connections.linear.workspace"),
					value: connection.workspace ? `linear.app/${connection.workspace}` : "",
				},
				{
					label: translate("connections.linear.teams"),
					value: connection.teams.length
						? connection.teams.join(", ")
						: translate("connections.linear.noTeams"),
				},
			];
}

/** How recent the last verified delivery has to be for a connection to have live events (#651). */
const LIVE_FOR_MS = 24 * 3_600_000;

/** A refusal after the last verified delivery is the state once that delivery is this old (#691; the CLI's `refusedAfter`). */
const REFUSED_AFTER_MS = 3_600_000;

/** The refusals the card names; any other code says "Deliveries refused" with the generic hint. */
const refusalKeys: Readonly<Record<string, "wrongSignature" | "staleDelivery">> = {
	invalid_signature: "wrongSignature",
	stale_delivery: "staleDelivery",
};

/** The note on a live line of a refusal in the last 24 hours (#691: the URL is public, anyone can send to it). */
function strayNote({ lastRejectedAt, lastRejectedReason }: OrgConnection, now: number): string {
	if (!lastRejectedAt || now - Date.parse(lastRejectedAt) >= LIVE_FOR_MS) {
		return "";
	}
	const refusal = refusalKeys[lastRejectedReason ?? ""];
	return translate(refusal ? `connections.health.stray.${refusal}` : "connections.health.stray", {
		when: day(lastRejectedAt),
	});
}

/**
 * Whether the service's webhook reaches the hub (#651): refused when a refusal came after the last verified delivery and
 * that one is an hour old or more, or none ever came (#691); none yet when nothing ever came; live with a verified
 * delivery in the last 24 hours (and a note of a refusal that wasn't the state); quiet otherwise. `now` is milliseconds.
 */
function healthOf(
	connection: OrgConnection,
	kind: ConnectionKind,
	now: number,
): ConnectionHealthViewModel {
	const service = serviceName(kind);
	const { lastDeliveryAt, lastRejectedAt, lastRejectedReason } = connection;
	const delivered = lastDeliveryAt ? Date.parse(lastDeliveryAt) : null;
	if (
		lastRejectedAt &&
		(delivered === null ||
			(Date.parse(lastRejectedAt) > delivered && now - delivered >= REFUSED_AFTER_MS))
	) {
		const refusal = refusalKeys[lastRejectedReason ?? ""];
		return {
			state: "refused",
			tone: "danger",
			text: translate(
				refusal ? `connections.health.refused.${refusal}` : "connections.health.refused",
			),
			hint: translate(
				refusal ? `connections.health.refused.${refusal}.hint` : "connections.health.refused.hint",
				{ service },
			),
		};
	}
	if (!lastDeliveryAt) {
		return {
			state: "noneYet",
			tone: "neutral",
			text: translate("connections.health.noneYet"),
			hint: translate("connections.health.noneYet.hint", { service }),
		};
	}
	if (now - Date.parse(lastDeliveryAt) < LIVE_FOR_MS) {
		const hint = strayNote(connection, now);
		return { state: "live", tone: "success", text: translate("connections.health.live"), hint };
	}
	return {
		state: "quiet",
		tone: "warning",
		text: translate("connections.health.quiet", { when: day(lastDeliveryAt) }),
		hint: translate("connections.health.quiet.hint", { service }),
	};
}

function cardOf(
	kind: ConnectionKind,
	connections: readonly OrgConnection[],
	now: number,
): ConnectionCardViewModel {
	const ofKind = connections.filter((connection) => connection.kind === kind);
	const active = ofKind.find((connection) => connection.status === "active") ?? null;
	const service = serviceName(kind);
	return {
		kind,
		title: service,
		gives: translate(`connections.${kind}.gives`),
		state: active ? "connected" : "none",
		connectedBy: active ? connectedLine(active) : "",
		facts: active ? factsOf(active, kind) : [],
		health: active ? healthOf(active, kind, now) : null,
		note: active && kind === "linear" ? translate("connections.linear.teamsNote") : "",
		connectLabel: translate("connections.connectLabel", { service }),
		revokeData: active ? { id: active.id, kind } : null,
		revokeLabel: translate("connections.revokeLabel", { service }),
		historyTitle: translate("connections.history", {
			count: ofKind.filter((connection) => connection.status === "revoked").length,
		}),
		history: ofKind
			.filter((connection) => connection.status === "revoked")
			.map(historyEntry)
			.sort((a, b) => b.revokedAt.localeCompare(a.revokedAt)),
		composeData: { kind },
	};
}

/**
 * One card per service, GitHub then Linear: connected (who, when, what it reads, whether its webhook reaches the hub at
 * `now`, in milliseconds), or not, with what it would give; revoked ones as history, newest first.
 */
export function toConnectionCards(
	connections: readonly OrgConnection[],
	now: number,
): ConnectionCardViewModel[] {
	return connectionKinds.map((kind) => cardOf(kind, connections, now));
}

const githubPermissions = [
	"connections.dialog.permission.pulls",
	"connections.dialog.permission.issues",
	"connections.dialog.permission.checks",
	"connections.dialog.permission.metadata",
] as const;
const githubEvents = [
	"connections.dialog.event.pullRequest",
	"connections.dialog.event.issues",
	"connections.dialog.event.checkSuite",
	"connections.dialog.event.checkRun",
] as const;
const linearEvents = [
	"connections.dialog.event.issues",
	"connections.dialog.event.comments",
] as const;
const githubSteps = [
	"connections.dialog.step.github.1",
	"connections.dialog.step.github.2",
	"connections.dialog.step.github.3",
	"connections.dialog.step.github.4",
	"connections.dialog.step.github.5",
] as const;
const linearSteps = [
	"connections.dialog.step.linear.1",
	"connections.dialog.step.linear.2",
	"connections.dialog.step.linear.3",
] as const;

/** The fields each service asks for, in order. */
const fieldsOf: Readonly<Record<ConnectionKind, readonly ConnectionField[]>> = {
	github: ["appId", "installationId", "privateKey", "webhookSecret"],
	linear: ["apiKey", "webhookSecret"],
};

function fieldHint(kind: ConnectionKind, id: ConnectionField): string {
	if (id === "webhookSecret") {
		return translate(
			kind === "github"
				? "connections.field.webhookSecret.githubHint"
				: "connections.field.webhookSecret.linearHint",
		);
	}
	return translate(`connections.field.${id}.hint`);
}

function fieldViewModel(draft: ConnectionDraft, id: ConnectionField): ConnectionFieldViewModel {
	const failure = draft.failure;
	const error = failure && errorTargetOf(failure.code) === id ? toConnectionMessage(failure) : null;
	const inputId = `connection-${id}`;
	return {
		id,
		inputId,
		hintId: `${inputId}-hint`,
		errorId: `${inputId}-error`,
		describedBy: error ? `${inputId}-hint ${inputId}-error` : `${inputId}-hint`,
		inputType: id === "appId" || id === "installationId" ? "text" : "password",
		label: translate(`connections.field.${id}`),
		hint: fieldHint(draft.kind, id),
		value: draft[id],
		error,
	};
}

/** Whether every field of the service is filled in (ids are digits): the hub decides whether they're right. */
export function canConnect(draft: ConnectionDraft): boolean {
	const filled = (value: string) => value.trim() !== "";
	const digits = (value: string) => /^\d+$/.test(value.trim());
	return draft.kind === "github"
		? digits(draft.appId) &&
				digits(draft.installationId) &&
				filled(draft.privateKey) &&
				filled(draft.webhookSecret)
		: filled(draft.apiKey) && filled(draft.webhookSecret);
}

/** The webhook URL the admin pastes into the service: this hub's address and the service's route. */
export function webhookUrlOf(origin: string, kind: ConnectionKind): string {
	return `${origin}/v1/webhooks/${kind}`;
}

/** The lines of a PEM text, for "ready (27 lines)"; the text itself is never shown. */
export function lineCountOf(text: string): number {
	return text.split("\n").filter((line) => line.trim() !== "").length;
}

/** The Connect dialog of a service: the steps, the values to paste into the service, and the fields with the hub's problems on theirs. */
export function toConnectionDialog(
	draft: ConnectionDraft,
	origin: string,
): ConnectionDialogViewModel {
	const { kind } = draft;
	const service = serviceName(kind);
	const failure = draft.failure;
	const github = kind === "github";
	return {
		kind,
		title: translate(github ? "connections.dialog.githubTitle" : "connections.dialog.linearTitle"),
		description: translate(
			github ? "connections.dialog.githubDescription" : "connections.dialog.linearDescription",
		),
		steps: (github ? githubSteps : linearSteps).map((key) => translate(key)),
		webhookUrl: {
			id: "webhook-url",
			label: translate("connections.dialog.webhookUrl"),
			value: webhookUrlOf(origin, kind),
		},
		webhookNote: translate("connections.dialog.webhookNote", { service }),
		permissionsTitle: github ? translate("connections.dialog.permissions") : "",
		permissions: github ? githubPermissions.map((key) => translate(key)) : [],
		eventsTitle: translate(
			github ? "connections.dialog.githubEvents" : "connections.dialog.linearEvents",
		),
		events: (github ? githubEvents : linearEvents).map((key) => translate(key)),
		fields: fieldsOf[kind].map((id) => fieldViewModel(draft, id)),
		privateKeyLines: lineCountOf(draft.privateKey),
		formError:
			failure && errorTargetOf(failure.code) === "form" ? toConnectionMessage(failure) : null,
		canConnect: canConnect(draft),
	};
}

/** What the confirmation says before a connection is revoked. */
export function toRevokeDialog(revocation: ConnectionRevocation | null): {
	title: string;
	description: string;
} {
	if (!revocation || !isConnectionKind(revocation.kind)) {
		return { title: "", description: "" };
	}
	return {
		title: translate("connections.revokeDialog.title", { service: serviceName(revocation.kind) }),
		description: translate(
			revocation.kind === "github"
				? "connections.revokeDialog.github"
				: "connections.revokeDialog.linear",
		),
	};
}

/** The page-level notice once the hub answered `master_key_missing`: what is missing, and the hub's hint on what to do. */
export function toBlockedNotice(failure: ConnectionFailure): {
	title: string;
	body: string;
	hint: string;
} {
	return {
		title: translate("connections.blocked.title"),
		body: translate("connections.blocked.body"),
		hint: failure.hint,
	};
}
