/**
 * The view scopes an open thread keeps its message state by (selection slice): the message the pointer or focus is on
 * (`r` reacts to it) and the one whose reaction picker is open.
 */
export function messageFocusScope(threadId: string): string {
	return `message-focus:${threadId}`;
}

export function messageReactScope(threadId: string): string {
	return `message-react:${threadId}`;
}
