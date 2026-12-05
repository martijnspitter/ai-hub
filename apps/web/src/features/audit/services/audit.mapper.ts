import { type TranslationKey, translate } from "@/core/i18n/translate";
import type { AuditEntry, AuditEntryViewModel } from "../types/audit.types";

/** The filter's value for "every kind" (a Select needs a value; the hub's `type` is then left out). */
export const allKinds = "all";

// The kinds the hub audits today, in the order the filter lists them. The set is open: a kind not here shows as the
// hub names it, so a newer hub never needs a client change.
const kindLabels: Readonly<Record<string, TranslationKey>> = {
	"user.role_changed": "audit.kind.user.role_changed",
	"user.deactivated": "audit.kind.user.deactivated",
	"user.reactivated": "audit.kind.user.reactivated",
	"user.tokens_revoked": "audit.kind.user.tokens_revoked",
	"user.login_linked": "audit.kind.user.login_linked",
	"session.token_issued": "audit.kind.session.token_issued",
	"wake.grant_created": "audit.kind.wake.grant_created",
	"wake.grant_revoked": "audit.kind.wake.grant_revoked",
	"agent.policy_changed": "audit.kind.agent.policy_changed",
	"runner.registered": "audit.kind.runner.registered",
	"runner.revoked": "audit.kind.runner.revoked",
};

const whenFormat = new Intl.DateTimeFormat("en-US", {
	year: "numeric",
	month: "short",
	day: "numeric",
	hour: "2-digit",
	minute: "2-digit",
	hour12: false,
	timeZone: "UTC",
});

const maxValueLength = 200;

/** A kind in words; one this app doesn't know stays as the hub names it. */
export function kindLabel(type: string): string {
	const key = kindLabels[type];
	return key ? translate(key) : type;
}

/** The choices of the kind filter: all, the kinds the hub audits, then any other kind seen in the log. */
export function kindOptions(seen: readonly string[]): { value: string; label: string }[] {
	const known = Object.keys(kindLabels);
	const others = seen.filter((type) => !known.includes(type));
	return [
		{ value: allKinds, label: translate("audit.filter.all") },
		...[...known, ...others].map((type) => ({ value: type, label: kindLabel(type) })),
	];
}

function valueText(value: unknown): string {
	const text = typeof value === "string" ? value : (JSON.stringify(value) ?? String(value));
	return text.length > maxValueLength ? `${text.slice(0, maxValueLength)}…` : text;
}

export function auditEntryViewModel(entry: AuditEntry): AuditEntryViewModel {
	const via = [entry.credential, entry.harness].filter((part): part is string => !!part);
	return {
		id: entry.id,
		what: kindLabel(entry.type),
		kind: entry.type,
		who: entry.actor.displayName,
		handle: `@${entry.actor.handle}`,
		when: `${whenFormat.format(new Date(entry.occurredAt))} UTC`,
		dateTime: entry.occurredAt,
		via: via.length > 0 ? translate("audit.via", { via: via.join(" · ") }) : "",
		subject: entry.subject,
		details: Object.entries(entry.payload).map(([key, value]) => ({
			key,
			value: valueText(value),
		})),
	};
}
