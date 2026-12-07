/** A command to run in a terminal, with this hub's URL and version filled in by the hub. */
export interface OnboardingCommand {
	/** `install`, `login`, `daemon_login`, `daemon`, `profile`; an open set. */
	readonly key: string;
	readonly command: string;
}

/** One line of the "Get started" checklist (`get_onboarding`). */
export interface OnboardingItem {
	/** `signed_in`, `hub_login`, `runner`, …; an open set, a newer hub may send keys this app doesn't know. */
	readonly key: string;
	/** Required items finish the checklist; the others are optional extras. */
	readonly required: boolean;
	readonly done: boolean;
	readonly commands: OnboardingCommand[];
}

/** A person's checklist, derived by the hub from what happened. */
export interface Onboarding {
	readonly hubUrl: string;
	readonly clientVersion: string;
	readonly dismissed: boolean;
	/** Every required item is done. */
	readonly done: boolean;
	/** Neither dismissed nor done: show it in the app's chrome. */
	readonly visible: boolean;
	readonly items: OnboardingItem[];
}

export interface CommandViewModel {
	readonly key: string;
	readonly label: string;
	readonly command: string;
}

export interface StepViewModel {
	readonly key: string;
	readonly label: string;
	readonly hint: string;
	readonly done: boolean;
	/** "Done" / "To do", for screen readers and the badge. */
	readonly status: string;
	readonly commands: readonly CommandViewModel[];
	/** Where the step is done in the app, when it is (not in a terminal). */
	readonly link: { readonly href: string; readonly label: string } | null;
	/** An action of the app that does the step (it has no page: `channel.browse` opens the command centre in the channels view). */
	readonly action: { readonly id: string; readonly label: string } | null;
}
