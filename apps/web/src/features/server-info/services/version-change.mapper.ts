import type { ServerInfo } from "../types/server-info.types";

/**
 * What a hub that now runs `current` means for a page that loaded with `loaded`: `none` (the same build), `newer`
 * (another build, but the page still works) or `incompatible` (outside ADR-0032's window, so writes may fail).
 */
export type VersionChange = "none" | "newer" | "incompatible";

type Versions = Pick<ServerInfo, "version" | "api_version">;

/**
 * ADR-0032: the server supports clients of its own API version and of the previous minor (before 1.0) or major (from
 * 1.0). A page is a client, so it stays compatible while its API version is the server's or the one before; one newer
 * than the server's (a rollback) or older than the window is not. An API version we can't read counts as incompatible
 * when it differs, since we can't tell.
 */
export function versionChange(loaded: Versions, current: Versions): VersionChange {
	if (loaded.api_version !== current.api_version) {
		return apiCompatible(loaded.api_version, current.api_version) ? "newer" : "incompatible";
	}
	return loaded.version === current.version ? "none" : "newer";
}

function apiCompatible(loaded: string, current: string): boolean {
	const page = parse(loaded);
	const server = parse(current);
	if (!page || !server) {
		return false;
	}
	if (page.major === server.major) {
		// Same major: before 1.0 the minor is the breaking part, from 1.0 any minor is compatible.
		if (server.major === 0) {
			return page.minor === server.minor || page.minor === server.minor - 1;
		}
		return page.minor <= server.minor;
	}
	// The previous major is inside the window once the server is at 1.0 or later.
	return server.major >= 1 && page.major === server.major - 1;
}

function parse(version: string): { major: number; minor: number } | null {
	const match = /^(\d+)\.(\d+)(?:\.\d+)?/.exec(version);
	return match ? { major: Number(match[1]), minor: Number(match[2]) } : null;
}
