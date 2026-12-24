/**
 * Where the chat posts: a channel, a direct conversation, or the conversation with your own agent (which starts with
 * its first message).
 */
export type ChatSpace =
	| { readonly kind: "channel"; readonly channel: string }
	| { readonly kind: "direct"; readonly conversationId: string }
	| { readonly kind: "self" };

/** Where a link in the chat goes: a space's chat, optionally with one of its threads open. */
export type SpaceLink =
	| { readonly kind: "channel"; readonly channel: string }
	| { readonly kind: "direct"; readonly conversationId: string }
	| { readonly kind: "self" };
