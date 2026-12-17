// English copy of the workshop's specimens of a machine's row (#813). Merged into the app bundle in app/i18n.ts.
export const en = {
	"machines.specimens.title": "Your machines",
	"machines.specimens.description":
		"The row of a machine your agent runs on (#813), as /agent and Settings → My agent draw it: online with every check passing, offline, an outdated version with its fix, a failing check with its detail and fix, no machine, and a phone's width. Sample data; the controls do nothing.",
	"machines.specimens.online": "Online: every check passing, said in one line",
	"machines.specimens.offline": "Offline: when it was last seen, its daemon stopped, with its fix",
	"machines.specimens.outdated": "Outdated: the version is behind this hub",
	"machines.specimens.failing": "A failing check: what was found and the fix",
	"machines.specimens.unreported": "The hub doesn't say yet: no version, no checks",
	"machines.specimens.none": "No machine yet: the command that connects one",
	"machines.specimens.phone": "On a phone",
	"machines.specimens.noneText":
		"No runner yet. In a checkout on your machine, run these two commands: the first registers the machine, the second starts your agent there.",
	"machines.specimens.noneCommand": "Run on your machine",
} as const;
