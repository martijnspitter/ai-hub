/// <reference types="vite/client" />
// Architecture rules Biome can't express (ADR-0018). Import boundaries and the hooks a view, use case or service may
// import live in biome.json; these check file layout and what a file holds.
import { readdirSync, readFileSync, statSync } from "node:fs";
import { basename, dirname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import { type ActionDefinition, emptyActionContext } from "@/core/actions/action";
import { ActionRegistry } from "@/core/actions/action-registry";
import { hasWhereLabel } from "@/features/command-centre/services/keyboard-help.mapper";

const src = join(dirname(fileURLToPath(import.meta.url)), "..", "src");

function files(dir: string): string[] {
	return readdirSync(dir).flatMap((name) => {
		const path = join(dir, name);
		return statSync(path).isDirectory() ? files(path) : [path];
	});
}

const all = files(src).map((path) => relative(src, path));
const read = (file: string) => readFileSync(join(src, file), "utf8");
const importsOf = (file: string) =>
	[...read(file).matchAll(/from\s+"([^"]+)"/g)].map((m) => m[1] ?? "");

const featureFolders = new Set([
	"actions",
	"i18n",
	"adapters",
	"commands",
	"repositories",
	"services",
	"store",
	"use-cases",
	"views",
	"types",
]);

/** The folder a file sits in, ignoring a `__tests__/` folder: `features/chat/services/x.ts` → `services`. */
const layerOf = (file: string) => basename(dirname(file));
const inTests = (file: string) => file.split("/").includes("__tests__");

/** Which file names a layer folder holds (anywhere in src: features and core alike). */
const layerFiles: Record<string, RegExp> = {
	"use-cases": /^use-[a-z0-9-]+\.use-case\.ts$/,
	views: /^[a-z0-9-]+\.view\.tsx$/,
	services: /^[a-z0-9-]+\.(service|mapper)\.ts$/,
};

/** Feature folders that hold actions: `actions/<name>.action.ts`. (`core/actions` is the framework, not a feature.) */
const actionFiles = all.filter(
	(file) => /^features\/[^/]+\/actions\//.test(file) && !inTests(file),
);

/** Every action the app registers, read from the action files themselves. */
const actionModules = import.meta.glob<Record<string, unknown>>(
	"../src/features/*/actions/*.action.ts",
	{
		eager: true,
	},
);
const allActions: ActionDefinition[] = Object.values(actionModules).flatMap((module) =>
	Object.values(module).flatMap((value) =>
		Array.isArray(value) ? (value as ActionDefinition[]) : [],
	),
);

/** The commands that have a handler: every `bus.register(XCommand, …)` / `.register(XCommand,` in the source. */
const handledCommands = new Set(
	all.flatMap((file) =>
		[...read(file).matchAll(/\.register\(\s*(\w+Command)\s*,/g)].map((m) => m[1]),
	),
);

/** A use case wires repositories, services and handlers: this many useEffect/useCallback/useMemo calls at most. */
const maxUseCaseHooks = 3;

describe("web architecture", () => {
	it("views import at most one use case", () => {
		const offenders = all
			.filter((file) => file.endsWith(".view.tsx"))
			.filter((file) => importsOf(file).filter((spec) => spec.endsWith(".use-case")).length > 1);
		expect(offenders).toEqual([]);
	});

	it("every command has a test in commands/__tests__ (it asserts the dispatch count), except a plain read command (ADR-0018, amended 2026-12-08): defineReadCommand is tested once", () => {
		const missing = all
			.filter((file) => file.endsWith(".command.ts"))
			.filter((file) => !/\bdefineReadCommand\(/.test(read(file)))
			.filter(
				(file) =>
					!all.includes(
						join(dirname(file), "__tests__", basename(file).replace(/\.ts$/, ".test.ts")),
					),
			);
		expect(missing).toEqual([]);
	});

	it("tests live in a __tests__ folder directly inside the layer folder they test", () => {
		const misplaced = all
			.filter((file) => /\.test\.tsx?$/.test(file))
			.filter((file) => {
				const parts = file.split("/");
				return (
					parts.at(-2) !== "__tests__" ||
					parts.indexOf("__tests__") !== parts.length - 2 ||
					parts.length < 4
				);
			});
		expect(misplaced).toEqual([]);
	});

	it("__tests__ folders hold only tests", () => {
		const unexpected = all.filter((file) => inTests(file) && !/\.test\.tsx?$/.test(file));
		expect(unexpected).toEqual([]);
	});

	it("use-cases/ holds only use-*.use-case.ts, views/ only *.view.tsx, services/ only *.service.ts and *.mapper.ts", () => {
		const unexpected = all
			.filter((file) => !inTests(file))
			.filter((file) => {
				const pattern = layerFiles[layerOf(file)];
				return pattern !== undefined && !pattern.test(basename(file));
			});
		expect(unexpected).toEqual([]);
	});

	it("app/ holds the composition root, router, store and styles: no folders, use cases or views", () => {
		const unexpected = all
			.filter((file) => file.startsWith("app/"))
			.filter(
				(file) =>
					file.split("/").length > 2 || file.endsWith(".view.tsx") || file.endsWith(".use-case.ts"),
			);
		expect(unexpected).toEqual([]);
	});

	it("a use-case file defines one function, its hook (mapping goes to a services/*.mapper.ts)", () => {
		const topLevelFunction =
			/^(?:export\s+)?(?:async\s+)?function\s|^(?:export\s+)?const\s+\w+\s*(?::[^=]+)?=\s*(?:async\s*)?(?:\([^)]*\)|\w+)\s*(?::[^=]+)?=>/gm;
		const offenders = all
			.filter((file) => file.endsWith(".use-case.ts"))
			.filter((file) => (read(file).match(topLevelFunction) ?? []).length > 1);
		expect(offenders).toEqual([]);
	});

	it(`use cases hold no state and call useEffect/useCallback/useMemo at most ${maxUseCaseHooks} times`, () => {
		const stateful = /\b(?:React\.)?(?:useState|useReducer|useRef|useLayoutEffect)\s*[<(]/;
		const wiring = /\b(?:useEffect|useCallback|useMemo)\s*[<(]/g;
		const offenders = all
			.filter((file) => file.endsWith(".use-case.ts"))
			.filter((file) => {
				const source = read(file);
				return stateful.test(source) || (source.match(wiring) ?? []).length > maxUseCaseHooks;
			});
		expect(offenders).toEqual([]);
	});

	it("features only use the agreed folders, an index.ts and a <feature>.feature.ts", () => {
		const unexpected = all
			.filter((file) => file.startsWith("features/"))
			.filter((file) => {
				const [, feature = "", second = "", third] = file.split("/");
				if (third !== undefined) {
					return !featureFolders.has(second);
				}
				return second !== "index.ts" && second !== `${feature}.feature.ts`;
			});
		expect(unexpected).toEqual([]);
	});

	it("each feature has a public index.ts", () => {
		const features = new Set(
			all.filter((file) => file.startsWith("features/")).map((file) => file.split("/")[1]),
		);
		const missing = [...features].filter(
			(feature) => !all.includes(`features/${feature}/index.ts`),
		);
		expect(missing).toEqual([]);
	});

	describe("actions (ADR-0033: an action only creates a command, and the command bus runs it)", () => {
		it("holds only *.action.ts files in a feature's actions/ folder", () => {
			expect(actionFiles.filter((file) => !/\.action\.ts$/.test(file))).toEqual([]);
			expect(actionFiles.length).toBeGreaterThan(0);
		});

		it("an action file imports only the action definition and commands (factories from commands/)", () => {
			const allowed = (spec: string) =>
				spec === "@/core/actions/action" ||
				// The command definition module: `withIdempotencyKey` (a retry keeps its first key), no logic.
				spec === "@/core/commands/command" ||
				// `withThenOpen` / `thenOpenIf`: "run, then open the result", a flag on the command's meta.
				spec === "@/core/commands/then-open" ||
				/^@\/core\/commands\/[a-z0-9-]+\.command$/.test(spec) ||
				/^\.\.\/commands\/[a-z0-9-]+\.command$/.test(spec);
			const offenders = actionFiles.flatMap((file) =>
				importsOf(file)
					.filter((spec) => !allowed(spec))
					.map((spec) => `${file}: ${spec}`),
			);
			expect(offenders).toEqual([]);
		});

		it("an action file holds no logic: no async code, dispatching, hooks, I/O or loops", () => {
			const forbidden =
				/\b(?:async|await|dispatch|fetch|localStorage|useSelector|use[A-Z]\w*|for|while|new Promise|\.then)\b/;
			const offenders = actionFiles.filter((file) =>
				forbidden.test(
					read(file)
						.split("\n")
						.filter((line) => !/^\s*(?:\/\/|\*|\/\*)/.test(line))
						.join("\n"),
				),
			);
			expect(offenders).toEqual([]);
		});

		it("every command an action creates has a handler on the command bus", () => {
			const used = actionFiles.flatMap((file) =>
				[...read(file).matchAll(/\b(\w+Command)\(/g)].map((m) => `${file}: ${m[1]}`),
			);
			const unhandled = used.filter((entry) => !handledCommands.has(entry.split(": ")[1] ?? ""));
			expect(unhandled).toEqual([]);
			expect(used.length).toBeGreaterThan(0);
		});

		it("every registered action creates a command (or none) from the context, never anything else", () => {
			expect(allActions.length).toBeGreaterThan(0);
			for (const action of allActions) {
				const command = action.command(emptyActionContext);
				expect(command === null || typeof command.type === "string", action.id).toBe(true);
			}
		});

		it("every action list a feature exports is registered by its <feature>.feature.ts", () => {
			const exported = actionFiles.flatMap((file) =>
				[...read(file).matchAll(/export const (\w+Actions)\b/g)].map((m) => ({
					feature: file.split("/")[1] ?? "",
					name: m[1] ?? "",
				})),
			);
			expect(exported.length).toBeGreaterThan(0);
			expect(
				exported.filter(
					({ feature, name }) =>
						!read(`features/${feature}/${feature}.feature.ts`).includes(`...${name}`),
				),
			).toEqual([]);
		});

		it("every feature is listed in app/features.ts (the workshop is loaded on demand)", () => {
			const camel = (name: string) =>
				name.replace(/-(\w)/g, (_, letter: string) => letter.toUpperCase());
			const listed = read("app/features.ts");
			const features = new Set(
				all.filter((file) => file.startsWith("features/")).map((file) => file.split("/")[1] ?? ""),
			);
			features.delete("workshop");
			expect([...features].filter((name) => !listed.includes(`\t${camel(name)}Feature,`))).toEqual(
				[],
			);
		});

		it("registers without a duplicate id or a keybinding conflict, and every context has a help label", () => {
			expect(() => new ActionRegistry().register(...allActions)).not.toThrow();
			expect(allActions.filter((action) => !hasWhereLabel(action.where))).toEqual([]);
		});
	});

	describe("every user action is a command and an action (#220)", () => {
		const useCaseFiles = all.filter(
			(file) => /^features\/[^/]+\/use-cases\//.test(file) && !inTests(file),
		);

		/** Services a use case may call: reads, and drafts or selections (a field's text, what is selected). */
		const readOrDraft = /^(?:load\w*|change\w*|restore|notify)$/;
		/** The draft and selection commands a handler may execute directly (typing is a command, not an action). */
		const draftCalls =
			/\.(?:changeDraft|changeDraftFile|changeConfirmation|changeNote|changeDevLogin|changeProfileForm|changeSelection|changeActivityLimit|changeEditor|changeMention|change|publish)\(/;
		/** Services that are not data services: they run the other services' commands. */
		const notDataServices = new Set([
			"ActionServiceToken",
			"ViewScopeServiceToken",
			"SelectionServiceToken",
			"ActionRegistryToken",
			"CommandViewRegistryToken",
		]);
		/** A use case that runs the listed item itself: its service decides which action it is. */
		const mayRun: Record<string, readonly string[]> = {
			"features/command-centre/use-cases/use-command-centre-root.use-case.ts": ["run"],
			"features/command-centre/use-cases/use-command-view.use-case.ts": ["runItem"],
		};

		it("a use case calls a service only to read or to change a draft or selection: an intent runs its action", () => {
			const offenders = useCaseFiles.flatMap((file) => {
				const source = read(file);
				const services = [...source.matchAll(/const (\w+) = useInjected\((\w+)Token\)/g)]
					.filter((m) => !notDataServices.has(`${m[2]}Token`))
					.map((m) => m[1] ?? "");
				return services.flatMap((name) =>
					[...source.matchAll(new RegExp(`\\b${name}\\.(\\w+)\\(`, "g"))]
						.map((m) => m[1] ?? "")
						.filter((method) => !readOrDraft.test(method) && !mayRun[file]?.includes(method))
						.map((method) => `${file}: ${name}.${method}()`),
				);
			});
			expect(offenders).toEqual([]);
		});

		/** The text a handler runs: its own and, one name at a time, the local functions it calls. */
		function handlerText(source: string, expression: string, seen = new Set<string>()): string {
			let text = expression;
			for (const [, name = ""] of expression.matchAll(/\b([a-z]\w*)\(/g)) {
				const definition = new RegExp(
					`\\n\\tconst ${name} = ([\\s\\S]*?)(?=\\n\\t(?:const|return|useEffect)\\b|$)`,
				).exec(source);
				if (definition && !seen.has(name)) {
					seen.add(name);
					text += handlerText(source, definition[1] ?? "", seen);
				}
			}
			const reference = /^\s*([a-z]\w*)\s*,?\s*$/.exec(expression)?.[1];
			if (reference && !seen.has(reference)) {
				seen.add(reference);
				const definition = new RegExp(
					`\\n\\tconst ${reference} = ([\\s\\S]*?)(?=\\n\\t(?:const|return|useEffect)\\b|$)`,
				).exec(source);
				text += handlerText(source, definition?.[1] ?? "", seen);
			}
			return text;
		}

		it("an on… handler of a use case runs an action, executes a draft or selection command, or reads", () => {
			const offenders: string[] = [];
			let checked = 0;
			for (const file of useCaseFiles) {
				const source = read(file);
				const block = /\n\t\thandlers: \{([\s\S]*?)\n\t\t\},?\n/.exec(source)?.[1] ?? "";
				const inline = /handlers: \{ (on[\s\S]*?) \}/.exec(source)?.[1];
				const body = inline ?? block;
				for (const entry of body.split(/\n\t\t\t(?=on[A-Z])/).concat(inline ? [] : [])) {
					const [, name = "", expression = ""] =
						/^\s*(on[A-Z]\w*)(?::|\s*\()\s*([\s\S]*)$/.exec(entry) ?? [];
					if (!name) {
						continue;
					}
					checked++;
					const text = handlerText(source, expression);
					const ok =
						/\bactions\.(?:run|runById|request)\(/.test(text) ||
						draftCalls.test(text) ||
						/\bscopes\.track\(/.test(text) ||
						/\bservice\.(?:load\w*|run|runItem)\(/.test(text);
					if (!ok) {
						offenders.push(`${file}: ${name}`);
					}
				}
			}
			expect(offenders).toEqual([]);
			expect(checked).toBeGreaterThan(40);
		});

		it("no navigation through the router outside app/router.tsx, the navigation adapter and the bootstrap", () => {
			const allowedFiles = new Set([
				"app/router.tsx",
				"app/bootstrap.ts",
				"core/adapters/navigation.adapter.tsx",
			]);
			const offenders = all
				.filter((file) => /\.tsx?$/.test(file) && !inTests(file) && !allowedFiles.has(file))
				.filter((file) => !file.startsWith("shared/api/"))
				.filter((file) => {
					const source = read(file);
					const router = /import\s*\{([^}]*)\}\s*from\s*"@tanstack\/react-router"/g;
					const names = [...source.matchAll(router)].flatMap((m) => (m[1] ?? "").split(","));
					return (
						names.some((name) => /^\s*(?:Link|useNavigate|useRouter)\b/.test(name)) ||
						/\brouter\.navigate\(|\buseNavigate\(/.test(source)
					);
				});
			expect(offenders).toEqual([]);
		});

		it("router.navigate is called only by the navigation handler's registration in the bootstrap", () => {
			const offenders = all
				.filter((file) => /\.tsx?$/.test(file) && !inTests(file) && !file.startsWith("shared/api/"))
				.filter((file) => file !== "app/bootstrap.ts")
				.filter((file) => /\brouter\.navigate\b/.test(read(file)));
			expect(offenders).toEqual([]);
			const bootstrap = read("app/bootstrap.ts");
			expect(bootstrap.match(/\brouter\.navigate\b/g)).toHaveLength(1);
			expect(bootstrap).toMatch(/createNavigateHandler\([\s\S]*?router\.navigate/);
		});

		it("no navigate closure: a feature registration takes no navigate function (use withThenOpen)", () => {
			const offenders = all
				.filter((file) => /\.tsx?$/.test(file) && !inTests(file) && file.startsWith("features/"))
				.filter((file) => /\bnavigate\s*[?:]\s*\(\s*path\s*:\s*string/.test(read(file)));
			expect(offenders).toEqual([]);
		});

		it("the inventory lists every registered action (docs/design/actions.md is generated: make gen-actions)", () => {
			const inventory = readFileSync(join(src, "../../../docs/design/actions.md"), "utf8");
			expect(allActions.filter((action) => !inventory.includes(`\`${action.id}\``))).toEqual([]);
		});
	});
});
