// English copy of the server-info feature. Merged into the app bundle in app/i18n.ts.
export const en = {
	"versionNotice.newer": "A new version of the hub is running",
	"versionNotice.newer.hint":
		"Reload to use it. Nothing reloads by itself, so your drafts are safe.",
	"versionNotice.incompatible": "This page is out of date",
	"versionNotice.incompatible.hint":
		"The hub no longer understands this page, so sending may fail. Reload to continue; your drafts are kept.",
	"versionNotice.reload": "Reload",
	"serverInfo.title": "This hub",
	"serverInfo.loading": "Loading…",
	"serverInfo.failed": "Couldn't load the hub's info.",
	"serverInfo.version": "Hub {version}",
	"serverInfo.version.release": "Hub {version} · release",
	"serverInfo.version.dev": "Hub {version} · dev build",
	"serverInfo.noInstaller": "A dev build has no installer: people build hub from source.",
	"serverInfo.install": "To add another machine, run this on it:",
	"serverInfo.apiVersion": "API {version}",
	"serverInfo.devMode": "dev mode",
} as const;
