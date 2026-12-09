/**
 * The repo a new thread is posted with: the one chosen, when it is not the channel's own (which the thread follows
 * anyway), else nothing.
 */
export function repoToSend(chosen: string, channelRepo: string): string | undefined {
	return chosen !== "" && chosen !== channelRepo ? chosen : undefined;
}
