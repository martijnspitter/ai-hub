import { useSelector } from "react-redux";
import { selectTaskChanges, selectTasks, type TasksRootState } from "../store/tasks.slice";
import type { Task } from "../types/tasks.types";

/** Tasks read so far, by id. */
export function useTasksRepository(): Readonly<Record<string, Task>> {
	return useSelector((state: TasksRootState) => selectTasks(state));
}

/** How many task events arrived: when it changes, what a view shows of tasks is read again. */
export function useTaskChangesRepository(): number {
	return useSelector((state: TasksRootState) => selectTaskChanges(state));
}
