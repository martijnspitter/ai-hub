import { translate } from "@/core/i18n/translate";
import type { Task, TaskViewModel } from "../types/tasks.types";

/** A task as the views show it: its state in words (never colour alone), and what it waits for. */
export function taskViewModel(task: Task): TaskViewModel {
	const status = (() => {
		switch (task.state) {
			case "open":
				return task.ready ? translate("tasks.status.ready") : translate("tasks.status.blocked");
			case "claimed":
				return translate("tasks.status.claimed", { agent: task.claimedBy ?? "" });
			case "held":
				return translate("tasks.status.held");
			case "done":
				return translate("tasks.status.done");
			case "failed":
				return translate("tasks.status.failed");
			case "cancelled":
				return translate("tasks.status.cancelled");
		}
	})();
	const tone = (() => {
		switch (task.state) {
			case "open":
				return task.ready ? ("accent" as const) : ("neutral" as const);
			case "claimed":
				return "warning" as const;
			case "held":
				return "neutral" as const;
			case "done":
				return "success" as const;
			case "failed":
				return "danger" as const;
			case "cancelled":
				return "neutral" as const;
		}
	})();
	return {
		id: task.id,
		title: task.title,
		status,
		tone,
		dependencies:
			task.dependsOn.length > 0
				? translate("tasks.dependsOn", { count: task.dependsOn.length })
				: null,
		assignee: task.assignee ? translate("tasks.assignee", { name: task.assignee }) : null,
		result: task.result,
		threadId: task.threadId,
		channel: task.channel,
	};
}

/** A channel's tasks, oldest first (ids are time-ordered). */
export function channelTasks(tasks: Readonly<Record<string, Task>>, channel: string): Task[] {
	return Object.values(tasks)
		.filter((task) => task.channel === channel)
		.sort((a, b) => (a.id < b.id ? -1 : a.id > b.id ? 1 : 0));
}

/** The task of a thread, if it has one. */
export function threadTask(tasks: Readonly<Record<string, Task>>, threadId: string): Task | null {
	return Object.values(tasks).find((task) => task.threadId === threadId) ?? null;
}
