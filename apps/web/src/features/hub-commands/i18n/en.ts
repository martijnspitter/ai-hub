// English copy of the hub-commands feature (Settings → Hub → Commands, #738). Merged into the app bundle in app/i18n.ts.
export const en = {
	"hubCommands.list": "The hub's commands",
	"hubCommands.loading": "Reading the hub's commands…",
	"hubCommands.failed": "Couldn't read the hub's commands.",
	"hubCommands.emptyMember":
		"The hub has no commands for you right now: an admin turned them off. Your own linked commands are still in ⌘K.",
	"hubCommands.noOffers": "No extension offered yet: everyone has the default commands only.",
	"hubCommands.offerHint":
		"To offer an extension to everyone, an admin runs hub extension offer <folder> on a machine that has its folder.",
	"hubCommands.memberHint":
		"Everyone on this hub can run these from ⌘K or with / in a thread. Admins turn them on and off.",
	"hubCommands.default": "Default",
	"hubCommands.version": "v{version}",
	"hubCommands.offeredBy": "Offered by {who} · {when}",
	"hubCommands.offered": "Offered {when}",
	"hubCommands.on": "On",
	"hubCommands.off": "Off",
	"hubCommands.showPrompt": "Show prompt",
	"hubCommands.withdraw": "Withdraw",
	"hubCommands.withdrawLabel": "Withdraw {name}",
	"hubCommands.withdrawTitle": "Withdraw {name}?",
	"hubCommands.withdrawLost":
		"Its commands leave everyone's list, and a run still waiting for an agent fails. Offering it again needs a newer version.",
	"hubCommands.withdrawCancel": "Cancel",
	"hubCommands.withdrawConfirm": "Withdraw",
	"actions.hubCommands.setEnabled": "Turn one of the hub's commands on or off",
	"actions.hubCommands.askWithdraw": "Withdraw an extension…",
	"actions.hubCommands.cancelWithdraw": "Keep the extension",
	"actions.hubCommands.withdraw": "Withdraw the extension",
} as const;
