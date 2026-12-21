import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import {
	type OrgChange,
	type OrgDraft,
	type OrgDraftChange,
	type OrgFailure,
	type OrgFormViewModel,
	type OrgListId,
	type OrgListViewModel,
	type OrgSettingSource,
	type OrgSettings,
	type OrgSourceViewModel,
	orgNameMaxLength,
} from "../types/org.types";

/** A domain as the hub keeps it: trimmed, lowercase, without a leading `@`. */
function normalizeDomain(value: string): string {
	return value.trim().toLowerCase().replace(/^@/, "");
}

/** An email address as the hub keeps it: trimmed and lowercase. */
function normalizeEmail(value: string): string {
	return value.trim().toLowerCase();
}

// The hub decides what is a domain and an email (`invalid_allowed_domain`, `invalid_allowed_email`); these only keep an
// obvious slip from becoming a chip.
function isDomain(domain: string): boolean {
	return (
		domain !== "" &&
		!/[@\s/]/.test(domain) &&
		domain.includes(".") &&
		!domain.startsWith(".") &&
		!domain.endsWith(".")
	);
}

function isEmail(email: string): boolean {
	const at = email.indexOf("@");
	return at > 0 && !/\s/.test(email) && isDomain(email.slice(at + 1));
}

const lists: Readonly<
	Record<OrgListId, { normalize: (value: string) => string; valid: (value: string) => boolean }>
> = {
	domains: { normalize: normalizeDomain, valid: isDomain },
	emails: { normalize: normalizeEmail, valid: isEmail },
};

const sorted = (values: string[]) => [...values].sort();
const sameList = (a: string[], b: string[]) =>
	a.length === b.length && sorted(a).every((value, i) => value === sorted(b)[i]);

const inputOf = (draft: OrgDraft | null, id: OrgListId) =>
	(id === "domains" ? draft?.domainInput : draft?.emailInput) ?? "";
const listOf = (settings: OrgSettings, draft: OrgDraft | null, id: OrgListId) =>
	(id === "domains" ? draft?.domains : draft?.emails) ?? settings[id];

/** A list with what was typed added to it: the same list when it is empty, a duplicate or not valid. */
export function withAdded(current: string[], id: OrgListId, input: string): string[] {
	const value = lists[id].normalize(input);
	return value === "" || !lists[id].valid(value) || current.includes(value)
		? [...current]
		: sorted([...current, value]);
}

/** What the draft says once what is typed into a list's field is added as a chip (a value that isn't valid stays typed). */
function listWithInput(settings: OrgSettings, draft: OrgDraft | null, id: OrgListId) {
	const input = inputOf(draft, id);
	const value = lists[id].normalize(input);
	return {
		list: withAdded(listOf(settings, draft, id), id, input),
		input: lists[id].valid(value) ? "" : input,
	};
}

/**
 * What Save does with what is typed into the lists' fields before it saves: the valid values become chips and their
 * fields empty. `null` while nothing is typed.
 */
export function pendingChange(
	settings: OrgSettings,
	draft: OrgDraft | null,
): OrgDraftChange | null {
	if (inputOf(draft, "domains").trim() === "" && inputOf(draft, "emails").trim() === "") {
		return null;
	}
	const domains = listWithInput(settings, draft, "domains");
	const emails = listWithInput(settings, draft, "emails");
	return {
		domains: domains.list,
		emails: emails.list,
		domainInput: domains.input,
		emailInput: emails.input,
	};
}

/** The change of the draft that adds what is typed into a list's field as a chip. */
export function addedChange(
	settings: OrgSettings,
	draft: OrgDraft | null,
	id: OrgListId,
): OrgDraftChange {
	const { list } = listWithInput(settings, draft, id);
	return id === "domains" ? { domains: list, domainInput: "" } : { emails: list, emailInput: "" };
}

/** The change of the draft that takes a chip away. */
export function removedChange(
	settings: OrgSettings,
	draft: OrgDraft | null,
	id: OrgListId,
	value: string,
): OrgDraftChange {
	const list = listOf(settings, draft, id).filter((entry) => entry !== value);
	return id === "domains" ? { domains: list } : { emails: list };
}

/** The draft with the pending values folded in: what Save would send. */
function foldedDraft(settings: OrgSettings, draft: OrgDraft | null): OrgDraft | null {
	const pending = pendingChange(settings, draft);
	return pending === null
		? draft
		: {
				...(draft ?? { domainInput: "", emailInput: "", failure: null }),
				...pending,
				failure: null,
			};
}

function inputProblem(id: OrgListId, input: string): string | null {
	const value = lists[id].normalize(input);
	if (value === "" || lists[id].valid(value)) {
		return null;
	}
	return translate(id === "domains" ? "org.domains.invalid" : "org.emails.invalid");
}

function nameProblem(settings: OrgSettings, draft: OrgDraft | null): string | null {
	const typed = draft?.name?.trim();
	if (typed === undefined) {
		return null;
	}
	if (typed === "") {
		return settings.name === "" ? null : translate("org.name.empty");
	}
	return [...typed].length > orgNameMaxLength ? translate("org.name.tooLong") : null;
}

/** Whether the environment sets the allow-list: then only the name can change here. */
const listsLocked = (settings: OrgSettings) => settings.allowListSource === "env";

/** What the draft changes against the settings (with what is typed into the fields added); empty when it says what they say. */
export function orgChange(settings: OrgSettings, draft: OrgDraft | null): OrgChange {
	const folded = foldedDraft(settings, draft);
	const name = folded?.name?.trim();
	const domains = listOf(settings, folded, "domains");
	const emails = listOf(settings, folded, "emails");
	return {
		...(name !== undefined && name !== "" && name !== settings.name ? { name } : {}),
		...(!listsLocked(settings) && !sameList(domains, settings.domains)
			? { domains: sorted(domains) }
			: {}),
		...(!listsLocked(settings) && !sameList(emails, settings.emails)
			? { emails: sorted(emails) }
			: {}),
	};
}

/** Whether the form can be saved: something changes and nothing typed is wrong. */
export function canSave(settings: OrgSettings, draft: OrgDraft | null): boolean {
	return (
		Object.keys(orgChange(settings, draft)).length > 0 &&
		nameProblem(settings, draft) === null &&
		inputProblem("domains", inputOf(draft, "domains")) === null &&
		inputProblem("emails", inputOf(draft, "emails")) === null
	);
}

/** What `org.save` needs as the action context's data (strings only): the version and the fields that change. */
export function toOrgSaveContext(change: OrgChange, settings: OrgSettings): Record<string, string> {
	return {
		version: String(settings.version),
		...(change.name !== undefined ? { name: change.name } : {}),
		...(change.domains !== undefined ? { domains: change.domains.join("\n") } : {}),
		...(change.emails !== undefined ? { emails: change.emails.join("\n") } : {}),
	};
}

function sourceOf(source: OrgSettingSource): OrgSourceViewModel {
	return { source, label: translate(`org.source.${source}`) };
}

function listViewModel(
	id: OrgListId,
	settings: OrgSettings,
	draft: OrgDraft | null,
): OrgListViewModel {
	const locked = listsLocked(settings);
	const input = inputOf(draft, id);
	const problem = inputProblem(id, input);
	return {
		id,
		label: translate(`org.${id}.label`),
		hint: translate(`org.${id}.hint`),
		chips: (locked ? settings[id] : listOf(settings, draft, id)).map((value) => ({
			value,
			removeLabel: translate(`org.${id}.remove`, { value }),
		})),
		emptyText: translate(`org.${id}.empty`),
		input,
		inputLabel: translate(`org.${id}.inputLabel`),
		placeholder: translate(`org.${id}.placeholder`),
		addLabel: translate(`org.${id}.add`),
		inputProblem: problem,
		canAdd: !locked && input.trim() !== "" && problem === null,
		source: sourceOf(settings.allowListSource),
		locked,
		lockedNote: locked ? translate("org.locked.note") : null,
	};
}

const knownProblems = [
	"allow_list_empty",
	"allow_list_locks_you_out",
	"org_setting_env_locked",
	"org_version_mismatch",
	"invalid_org_name",
	"invalid_allowed_domain",
	"invalid_allowed_email",
] as const;

/** What a refused save says: our copy for the codes the form knows, else the hub's title; the hub's hint follows. */
export function toOrgFailure(code: string, title: string, hint: string | undefined): OrgFailure {
	return {
		code,
		title:
			code === "org_version_mismatch"
				? translate("org.problem.org_version_mismatch")
				: knownProblems.find((known) => known === code)
					? translate(`org.problem.${code as (typeof knownProblems)[number]}`)
					: title,
		hint: code === "org_version_mismatch" ? "" : (hint ?? ""),
	};
}

/** The form of Settings → Hub → Org: the settings with what the admin typed over them. */
export function toOrgForm(
	settings: OrgSettings,
	draft: OrgDraft | null,
	saving: boolean,
): OrgFormViewModel {
	const domains = listViewModel("domains", settings, draft);
	const emails = listViewModel("emails", settings, draft);
	const failure = draft?.failure ?? null;
	return {
		name: {
			value: draft?.name ?? settings.name,
			maxLength: orgNameMaxLength,
			source: sourceOf(settings.nameSource),
			problem: nameProblem(settings, draft),
		},
		domains,
		emails,
		openNotice:
			settings.domains.length === 0 && settings.emails.length === 0
				? translate("org.open.notice")
				: null,
		unmatched:
			settings.unmatchedPeople > 0
				? {
						text:
							settings.unmatchedPeople === 1
								? translate("org.unmatched.one")
								: translate("org.unmatched.other", { count: settings.unmatchedPeople }),
						linkLabel: translate("org.unmatched.link"),
						href: paths.settings("members"),
					}
				: null,
		failure: failure
			? { message: failure.title, hint: failure.hint === "" ? null : failure.hint }
			: null,
		canSave: canSave(settings, draft) && !saving,
		saving,
	};
}
