import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import type { Task } from "../types/tasks.types";
import { tasksEventTypes } from "./tasks-events";

export interface TasksState {
	/** Tasks read so far, by id. */
	readonly tasks: Record<string, Task>;
	/** Counts the task events that arrived: a task event names people only by id, so views read their tasks again. */
	readonly changes: number;
}

const initialState: TasksState = { tasks: {}, changes: 0 };

const eventTypes: ReadonlySet<string> = new Set(tasksEventTypes);

// Tasks come from list_tasks. A task event says that something changed but names the agents only by id, so it counts
// as a change and the views that show tasks read them again (the way the cockpit reads thread grants again).
const tasksSlice = createSlice({
	name: "tasks",
	initialState,
	reducers: {
		tasksLoaded(state, action: PayloadAction<readonly Task[]>) {
			for (const task of action.payload) {
				state.tasks[task.id] = task;
			}
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(signedOut, () => initialState)
			.addCase(eventsReceived, (state, action) => {
				if (action.payload.some((event) => eventTypes.has(event.type))) {
					state.changes += 1;
				}
			});
	},
});

export const { tasksLoaded } = tasksSlice.actions;
export const tasksReducer = tasksSlice.reducer;

export interface TasksRootState {
	readonly tasks: TasksState;
}

export const selectTasks = (state: TasksRootState) => state.tasks.tasks;
export const selectTaskChanges = (state: TasksRootState) => state.tasks.changes;
