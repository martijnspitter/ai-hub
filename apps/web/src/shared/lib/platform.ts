/** Whether the person is on a Mac (key caps read ⌘ there, Ctrl elsewhere). */
export function isMacPlatform(): boolean {
	return typeof navigator !== "undefined" && /mac|iphone|ipad/i.test(navigator.platform);
}
