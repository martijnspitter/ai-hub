import "./app/styles.css";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./app/app";
import { bootstrapApp } from "./app/bootstrap";

const root = document.getElementById("root");
if (!root) {
	throw new Error("missing #root element");
}

const app = bootstrapApp();

createRoot(root).render(
	<StrictMode>
		<App store={app.store} container={app.container} router={app.router} />
	</StrictMode>,
);

app.startEventStream();
