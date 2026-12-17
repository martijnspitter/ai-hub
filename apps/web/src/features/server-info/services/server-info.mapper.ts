import { translate } from "@/core/i18n/translate";
import type { ServerInfo } from "../types/server-info.types";

export interface ServerInfoViewModel {
	readonly version: string;
	readonly apiVersion: string;
	readonly devMode: boolean;
	/** What a dev build says instead of an installer; null for a release. */
	readonly noInstaller: string | null;
	/** A release's one command to add another machine, with the words that say what it is for; null without one. */
	readonly install: { readonly label: string; readonly command: string } | null;
}

/**
 * Settings → Hub → About, "This hub": the version and whether it is a release or a dev build (the hub says which, #813; not
 * dev *mode*, which is how it runs), then the install command of a release, or what a dev build has instead.
 */
export function toServerInfoViewModel(info: ServerInfo): ServerInfoViewModel {
	const release = info.build === "release";
	return {
		version: translate(release ? "serverInfo.version.release" : "serverInfo.version.dev", {
			version: info.version,
		}),
		apiVersion: translate("serverInfo.apiVersion", { version: info.api_version }),
		devMode: info.dev,
		noInstaller: release ? null : translate("serverInfo.noInstaller"),
		install:
			release && info.install_command
				? { label: translate("serverInfo.install"), command: info.install_command }
				: null,
	};
}
