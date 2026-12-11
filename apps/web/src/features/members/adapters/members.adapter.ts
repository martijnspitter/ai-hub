import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { MemberRole, OrgMember } from "../types/members.types";

export interface IMembersAdapter {
	/** Everyone in the org (`list_users`, all pages), deactivated people included. */
	listMembers(): Promise<OrgMember[]>;
	/** Makes a person an admin or a member (`set_user_role`, admins); it arrives as `user.role_changed`. */
	setUserRole(id: string, role: MemberRole, key: string): Promise<void>;
	/** Ends a person's access (`deactivate_user`, admins); it arrives as `user.deactivated`. */
	deactivateUser(id: string, key: string): Promise<void>;
	/** Lets a person sign in again (`reactivate_user`, admins); it arrives as `user.reactivated`. */
	reactivateUser(id: string, key: string): Promise<void>;
}

export const MembersAdapterToken = createToken<IMembersAdapter>("MembersAdapter");

const PAGE_SIZE = 100;

export function createMembersAdapter(client: HubApiClient): IMembersAdapter {
	const header = (key: string) => ({ "Idempotency-Key": key });
	return {
		async listMembers() {
			const members: OrgMember[] = [];
			let after: string | undefined;
			do {
				const page = await unwrap(
					client.GET("/users", {
						params: { query: after ? { limit: PAGE_SIZE, after } : { limit: PAGE_SIZE } },
					}),
				);
				members.push(
					...page.data.map((user) => ({
						id: user.id,
						handle: user.handle,
						displayName: user.display_name,
						email: user.email,
						role: user.role,
						deactivatedAt: user.deactivated_at ?? null,
						createdAt: user.created_at,
					})),
				);
				after = page.next_cursor ?? undefined;
			} while (after);
			return members;
		},
		async setUserRole(id, role, key) {
			await unwrap(
				client.POST("/admin/users/{user}/role", {
					params: { path: { user: id }, header: header(key) },
					body: { role },
				}),
			);
		},
		async deactivateUser(id, key) {
			await unwrap(
				client.POST("/admin/users/{user}/deactivate", {
					params: { path: { user: id }, header: header(key) },
				}),
			);
		},
		async reactivateUser(id, key) {
			await unwrap(
				client.POST("/admin/users/{user}/reactivate", {
					params: { path: { user: id }, header: header(key) },
				}),
			);
		},
	};
}
