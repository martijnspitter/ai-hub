/** The services an admin can connect the org to (ADR-0037). */
export const connectionKinds = ["github", "linear"] as const;
export type ConnectionKind = (typeof connectionKinds)[number];

/** A person as a connection names them: who set it up, who revoked it. `name` is "" when the hub no longer knows them. */
interface ConnectionActor {
	readonly id: string;
	readonly name: string;
}

/** A connection of the org (`list_connections`, ADR-0037). Never holds a credential: the hub never returns one. */
export interface OrgConnection {
	readonly id: string;
	readonly kind: string;
	readonly status: "active" | "revoked";
	/** GitHub: the App's id; 0 for Linear. */
	readonly appId: number;
	/** GitHub: the installation's id; 0 for Linear. */
	readonly installationId: number;
	/** Linear: the workspace's URL key. */
	readonly workspace: string;
	/** Linear: the keys of the teams whose issues the hub links. */
	readonly teams: string[];
	readonly createdBy: ConnectionActor;
	readonly createdAt: string;
	readonly revokedBy: ConnectionActor | null;
	readonly revokedAt: string | null;
	/** When the hub last received a delivery from the service's webhook with a valid signature (#651); null when it never has. */
	readonly lastDeliveryAt: string | null;
	/** When the hub last refused a delivery from the service's webhook; null when it never has. */
	readonly lastRejectedAt: string | null;
	/** Why it refused the last one: `invalid_signature`, `stale_delivery`, …; null when none was refused. */
	readonly lastRejectedReason: string | null;
}

/** A problem the hub answered a Connect with: the dialog shows it on its field, or on the form. */
export interface ConnectionFailure {
	readonly code: string;
	readonly title: string;
	readonly hint: string;
}

/**
 * What an admin typed into the Connect dialog of a view: the only place the private key, the API key and the webhook
 * secret live in the browser (ADR-0012). It is dropped when the dialog closes, on a successful Connect and when the
 * view unmounts, and never goes into a notice, a log or the URL.
 */
export interface ConnectionDraft {
	/** The service the dialog connects. */
	readonly kind: ConnectionKind;
	readonly appId: string;
	readonly installationId: string;
	readonly privateKey: string;
	readonly apiKey: string;
	readonly webhookSecret: string;
	/** What the hub answered the last Connect with; cleared by the next edit. */
	readonly failure: ConnectionFailure | null;
}

/** The fields an admin types (what `change` of a draft merges in). */
type ConnectionDraftFields = Partial<
	Pick<ConnectionDraft, "appId" | "installationId" | "privateKey" | "apiKey" | "webhookSecret">
>;

/** What a draft change merges in: opens the dialog for a kind, edits a field, or records the hub's answer. */
export type ConnectionDraftChange = ConnectionDraftFields & {
	readonly kind?: ConnectionKind;
	readonly failure?: ConnectionFailure | null;
};

/** The connection an admin is asked to confirm the revocation of. */
export interface ConnectionRevocation {
	readonly id: string;
	readonly kind: string;
}

/** What Connect sends. Numbers are typed text here; the adapter makes them numbers. */
export interface CreateConnectionInput {
	readonly kind: ConnectionKind;
	readonly appId: string;
	readonly installationId: string;
	readonly privateKey: string;
	readonly apiKey: string;
	readonly webhookSecret: string;
}

/** The fields of the dialog a problem can land on; `form` is the dialog itself. */
export type ConnectionField =
	| "appId"
	| "installationId"
	| "privateKey"
	| "apiKey"
	| "webhookSecret";
export type ConnectionErrorTarget = ConnectionField | "form";

/** A message with the hub's hint. */
export interface ConnectionMessage {
	readonly message: string;
	readonly hint: string;
}

/** One line of a card: "App id", "123456". */
interface ConnectionFactViewModel {
	readonly label: string;
	readonly value: string;
}

/** A revoked connection under a card. */
export interface ConnectionHistoryViewModel {
	readonly id: string;
	/** "Revoked by Anna on Dec 11, 2026". */
	readonly text: string;
	/** "Connected by Anna on Dec 10, 2026". */
	readonly connected: string;
	readonly revokedAt: string;
}

/**
 * Whether the service's webhook reaches the hub (#651): live (a verified delivery in the last 24 hours), none yet (never
 * one), quiet (none since a date) or refused (a delivery was refused, a wrong signature most often, and no verified one
 * came after it while the last verified one is an hour old or more, #691).
 */
type ConnectionHealthState = "live" | "noneYet" | "quiet" | "refused";

/** The line of a connected card that says whether the hub hears from the service. */
export interface ConnectionHealthViewModel {
	readonly state: ConnectionHealthState;
	readonly tone: "success" | "neutral" | "warning" | "danger";
	/** "Live events", "No live events yet", "No live events since Dec 1, 2026", "Deliveries refused: wrong signature". */
	readonly text: string;
	/** What to check or fix; on a live line, a quiet note of a refusal of the last day (#691); "" when all is well. */
	readonly hint: string;
}

/** The card of one service on the Connections page. */
export interface ConnectionCardViewModel {
	readonly kind: ConnectionKind;
	readonly title: string;
	readonly gives: string;
	readonly state: "none" | "connected";
	/** "Connected by Anna on Dec 10, 2026"; "" when not connected. */
	readonly connectedBy: string;
	readonly facts: readonly ConnectionFactViewModel[];
	/** Whether the service's webhook reaches the hub; null when not connected. */
	readonly health: ConnectionHealthViewModel | null;
	/** The line under the Linear teams: "Only these teams' issues are linked."; "" otherwise. */
	readonly note: string;
	readonly connectLabel: string;
	/** The active connection's context data for `connections.askRevoke`; null when not connected. */
	readonly revokeData: Readonly<Record<string, string>> | null;
	readonly revokeLabel: string;
	readonly historyTitle: string;
	readonly history: readonly ConnectionHistoryViewModel[];
	readonly composeData: Readonly<Record<string, string>>;
}

/** A field of the Connect dialog, as the view draws it. */
export interface ConnectionFieldViewModel {
	readonly id: ConnectionField;
	/** The ids the label, the hint and the problem are tied to the control by. */
	readonly inputId: string;
	readonly hintId: string;
	readonly errorId: string;
	/** `aria-describedby`: the hint, and the problem when there is one. */
	readonly describedBy: string;
	/** `password` for what is secret (the key and the secrets), `text` for the ids. */
	readonly inputType: "text" | "password";
	readonly label: string;
	readonly hint: string;
	readonly value: string;
	/** The hub's answer for this field, or null. */
	readonly error: ConnectionMessage | null;
}

/** A value to paste into the service's settings, with Copy. */
interface ConnectionPasteValueViewModel {
	readonly id: string;
	readonly label: string;
	readonly value: string;
}

/** The Connect dialog. */
export interface ConnectionDialogViewModel {
	readonly kind: ConnectionKind;
	readonly title: string;
	readonly description: string;
	/** The steps in the service, in short. */
	readonly steps: readonly string[];
	readonly webhookUrl: ConnectionPasteValueViewModel;
	/** "Use the public HTTPS address…" */
	readonly webhookNote: string;
	readonly permissionsTitle: string;
	readonly permissions: readonly string[];
	readonly eventsTitle: string;
	readonly events: readonly string[];
	readonly fields: readonly ConnectionFieldViewModel[];
	/** How many lines the private key in the draft has (it is counted, never shown). */
	readonly privateKeyLines: number;
	/** A problem about the whole form (`connection_unverified`, an unreachable hub), or null. */
	readonly formError: ConnectionMessage | null;
	readonly canConnect: boolean;
}
