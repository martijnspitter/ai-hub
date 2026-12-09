import { createContext, useContext } from "react";

/** What a chip shows of an agent it can name: whose agent it is, and the hover text that says so in full (ADR-0027). */
export interface MentionedAgent {
	/** Whose it is, drawn beside the mention ("· Anna"); "" for an agent that acts for nobody. */
	readonly byline: string;
	readonly title: string;
}

/** Who a mention names, by the text after the `@` (a handle or a mention name); null when it names no agent known here. */
export type ResolveMention = (name: string) => MentionedAgent | null;

const unknown: ResolveMention = () => null;

/** The handle of an agent a message mentions, by its id (`agt_…`): what a hub notice names ("CI failed" → the agent whose PR it is). */
export type ResolveMentionedId = (id: string) => string | null;

const MentionIdContext = createContext<ResolveMentionedId>(() => null);

/** Provides how the ids of a message's mentions resolve to agent handles; the app shell mounts it with `MentionProvider`. */
export const MentionIdProvider = MentionIdContext.Provider;

/** How a message's mentioned ids resolve to agent handles; without a provider they resolve to nobody. */
export function useResolveMentionedId(): ResolveMentionedId {
	return useContext(MentionIdContext);
}

const MentionContext = createContext<ResolveMention>(unknown);

/** Provides how mention chips resolve agents to everything rendered inside; the app shell mounts it once. */
export const MentionProvider = MentionContext.Provider;

/** How the chips of the rendered text resolve agents; without a provider they name nobody. */
export function useResolveMention(): ResolveMention {
	return useContext(MentionContext);
}
