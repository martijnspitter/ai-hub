/** Which of the four authors wrote a message (#160), or the hub itself. */
export type AuthorKind = "me" | "myAgent" | "person" | "agent" | "system";

/**
 * Who wrote a message, as the thread shows it (#160). Shape and label always carry the kind, never colour alone: people
 * are round with initials, agents a hexagon (reserved for agents, no initials), the hub a neutral square.
 */
export interface AuthorViewModel {
	readonly kind: AuthorKind;
	/** "You", "Your agent", "Anna", "Anna's agent", or the hub's name. */
	readonly name: string;
	/** "@anna", "@anna/agent". */
	readonly handle: string;
	/** "on behalf of Anna" for another person's agent (ADR-0027); null otherwise. */
	readonly onBehalfOf: string | null;
	/** A person's initials, for the round avatar; null for agents and the hub. */
	readonly initials: string | null;
	readonly shape: "round" | "hexagon" | "square";
	readonly isAgent: boolean;
	/** An agent's id, to link its profile page (#172); null for people and the hub. */
	readonly agentId: string | null;
	/**
	 * The unit colour (`data-unit`, "1"–"8"), derived from the person's id: an agent gets its owner's, so a person and
	 * their agent read as one unit (ADR-0005); "system" for the hub's notices.
	 */
	readonly unit: string;
	/** The whole attribution in words, e.g. "Anna's agent · on behalf of Anna": the message's accessible name. */
	readonly label: string;
}
