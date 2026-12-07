import type { TranslationKey } from "@/core/i18n/translate";
import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import type {
	CommandViewModel,
	Onboarding,
	OnboardingCommand,
	OnboardingItem,
	StepViewModel,
} from "../types/onboarding.types";

// The keys of the checklist's items and commands are the hub's (an open set): a key this app doesn't know shows as
// it is, so a newer hub never breaks the page.
const stepKeys: Readonly<Record<string, { label: TranslationKey; hint: TranslationKey }>> = {
	signed_in: { label: "onboarding.step.signedIn", hint: "onboarding.hint.signedIn" },
	hub_login: { label: "onboarding.step.hubLogin", hint: "onboarding.hint.hubLogin" },
	runner: { label: "onboarding.step.runner", hint: "onboarding.hint.runner" },
	first_message: { label: "onboarding.step.firstMessage", hint: "onboarding.hint.firstMessage" },
	first_answer: { label: "onboarding.step.firstAnswer", hint: "onboarding.hint.firstAnswer" },
	profile: { label: "onboarding.step.profile", hint: "onboarding.hint.profile" },
	channel: { label: "onboarding.step.channel", hint: "onboarding.hint.channel" },
	invite: { label: "onboarding.step.invite", hint: "onboarding.hint.invite" },
};

const commandLabels: Readonly<Record<string, TranslationKey>> = {
	install: "onboarding.command.install",
	login: "onboarding.command.login",
	daemon_login: "onboarding.command.daemonLogin",
	daemon: "onboarding.command.daemon",
	profile: "onboarding.command.profile",
};

/** Where a step is done in the app rather than in a terminal. */
function linkOf(key: string): StepViewModel["link"] {
	switch (key) {
		case "first_message":
			return { href: paths.me, label: translate("onboarding.link.me") };
		case "runner":
			return { href: paths.sessions, label: translate("onboarding.link.agent") };
		default:
			return null;
	}
}

/** The action that does a step in the app, when it is one (the channels view of the command centre has no route). */
function actionOf(key: string): StepViewModel["action"] {
	return key === "channel"
		? { id: "channel.browse", label: translate("onboarding.action.channel") }
		: null;
}

export function commandViewModel(command: OnboardingCommand): CommandViewModel {
	const label = commandLabels[command.key];
	return {
		key: command.key,
		label: label ? translate(label) : command.key,
		command: command.command,
	};
}

export function stepViewModel(item: OnboardingItem): StepViewModel {
	const keys = stepKeys[item.key];
	return {
		key: item.key,
		label: keys ? translate(keys.label) : item.key,
		hint: keys ? translate(keys.hint) : "",
		done: item.done,
		status: translate(item.done ? "onboarding.status.done" : "onboarding.status.todo"),
		commands: item.commands.map(commandViewModel),
		link: linkOf(item.key),
		action: actionOf(item.key),
	};
}

/** The required steps, and the optional extras after them. */
export function stepsOf(onboarding: Onboarding): {
	readonly required: readonly StepViewModel[];
	readonly more: readonly StepViewModel[];
} {
	return {
		required: onboarding.items.filter((i) => i.required).map(stepViewModel),
		more: onboarding.items.filter((i) => !i.required).map(stepViewModel),
	};
}

/** "2 of 5 steps done": the required steps. */
export function progressOf(onboarding: Onboarding): {
	readonly done: number;
	readonly total: number;
} {
	const required = onboarding.items.filter((i) => i.required);
	return { done: required.filter((i) => i.done).length, total: required.length };
}

/** The first required step still to do, or null. */
export function nextStepOf(onboarding: Onboarding): StepViewModel | null {
	const next = onboarding.items.find((i) => i.required && !i.done);
	return next ? stepViewModel(next) : null;
}

/** The commands of an item, by its key (the runner's, for the empty states that show them). */
export function commandsOf(
	onboarding: Onboarding | null,
	key: string,
): readonly CommandViewModel[] {
	return (onboarding?.items.find((i) => i.key === key)?.commands ?? []).map(commandViewModel);
}

/** Whether an item is done; false before the checklist is known. */
export function isDone(onboarding: Onboarding | null, key: string): boolean {
	return onboarding?.items.find((i) => i.key === key)?.done ?? false;
}
