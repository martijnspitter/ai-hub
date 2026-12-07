// Public surface of the tasks feature: the state of the task a thread is.

export { type TasksRootState, tasksReducer } from "./store/tasks.slice";
export { tasksEventTypes } from "./store/tasks-events";
export { registerTasksFeature } from "./tasks.feature";
export { ThreadTaskView } from "./views/thread-task.view";
