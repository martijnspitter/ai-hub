/** Anyone or anything that acted: what an `Actor` of the API has, without depending on its generated type. */
export interface NamedActor {
	readonly id: string;
	readonly display_name: string;
	readonly on_behalf_of?: NamedActor;
}

/** A change of a name, as the event stream announces it (#402). */
export type NameChange =
	| { readonly kind: "user"; readonly userId: string; readonly displayName: string }
	| {
			readonly kind: "agent";
			readonly agentId: string;
			readonly displayName: string;
			/** The name its owner gave it; "" when it is back to the derived name. */
			readonly customName: string;
			/** What its name is mentioned as (`@ziggy`); "" when the name is derived. */
			readonly mentionName: string;
	  };

/** How a personal agent is shown until its owner names it ("Anna's agent"); the hub's own rule (identity.AgentDisplayName). */
export function derivedAgentName(owner: string): string {
	return owner.endsWith("s") ? `${owner}' agent` : `${owner}'s agent`;
}

/**
 * The actor after a name change: a renamed person is renamed wherever they appear, and so is their agent when it still
 * carries the derived name (the hub's projector does the same; an agent its owner named keeps its name). The same
 * object comes back when nothing changes, so reducers can tell.
 */
export function renamedActor<T extends NamedActor>(actor: T, change: NameChange): T {
	const owner = actor.on_behalf_of;
	if (change.kind === "agent") {
		return actor.id === change.agentId && actor.display_name !== change.displayName
			? { ...actor, display_name: change.displayName }
			: actor;
	}
	if (actor.id === change.userId) {
		return actor.display_name === change.displayName
			? actor
			: { ...actor, display_name: change.displayName };
	}
	if (owner?.id === change.userId) {
		const wasDerived = actor.display_name === derivedAgentName(owner.display_name);
		return {
			...actor,
			display_name: wasDerived ? derivedAgentName(change.displayName) : actor.display_name,
			on_behalf_of: renamedActor(owner, change),
		};
	}
	return actor;
}
