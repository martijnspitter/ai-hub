import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { components } from "@/shared/api/schema.gen";
import type { Onboarding } from "../types/onboarding.types";

type ApiOnboarding = components["schemas"]["Onboarding"];

export interface IOnboardingAdapter {
	/** The person's own checklist (`get_onboarding`). */
	getOnboarding(): Promise<Onboarding>;
	/** Hides it for good (`dismiss_onboarding`, owner-only). */
	dismissOnboarding(key: string): Promise<void>;
}

export const OnboardingAdapterToken = createToken<IOnboardingAdapter>("OnboardingAdapter");

export function toOnboarding(o: ApiOnboarding): Onboarding {
	return {
		hubUrl: o.hub_url,
		clientVersion: o.client_version,
		dismissed: o.dismissed,
		done: o.done,
		visible: o.visible,
		items: o.items.map((item) => ({
			key: item.key,
			required: item.required,
			done: item.done,
			commands: item.commands.map((c) => ({ key: c.key, command: c.command })),
		})),
	};
}

export function createOnboardingAdapter(client: HubApiClient): IOnboardingAdapter {
	return {
		async getOnboarding() {
			return toOnboarding(await unwrap(client.GET("/me/onboarding")));
		},
		async dismissOnboarding(key) {
			await unwrap(
				client.POST("/me/onboarding/dismiss", { params: { header: { "Idempotency-Key": key } } }),
			);
		},
	};
}
