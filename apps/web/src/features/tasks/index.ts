// Public surface of the tasks feature: a channel's task list and the state of the task a thread is.

export { type TasksRootState, tasksReducer } from "./store/tasks.slice";
export { tasksEventTypes } from "./store/tasks-events";
export { registerTasksFeature } from "./tasks.feature";
export { TaskListView } from "./views/task-list.view";
export { ThreadTaskView } from "./views/thread-task.view";
