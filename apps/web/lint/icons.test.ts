// The favicon set (#247): index.html links every icon, the files exist, the manifest points at real files and its
// theme colour is the light canvas.
import { existsSync, readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const publicFile = (name: string) => join(root, "public", name);

describe("the icon set", () => {
	const html = readFileSync(join(root, "index.html"), "utf8");

	it("is linked from index.html and exists in public/", () => {
		for (const file of ["favicon.svg", "favicon.ico", "apple-touch-icon.png", "site.webmanifest"]) {
			expect(html, file).toContain(`href="/${file}"`);
			expect(existsSync(publicFile(file)), file).toBe(true);
		}
	});

	it("has an SVG favicon that follows prefers-color-scheme", () => {
		expect(readFileSync(publicFile("favicon.svg"), "utf8")).toContain("prefers-color-scheme:dark");
	});

	it("has a manifest naming real icons and the light canvas as theme colour", () => {
		const manifest = JSON.parse(readFileSync(publicFile("site.webmanifest"), "utf8")) as {
			name: string;
			theme_color: string;
			icons: { src: string }[];
		};
		expect(manifest.name).toBe("AI Hub");
		for (const icon of manifest.icons) {
			expect(existsSync(publicFile(icon.src.slice(1))), icon.src).toBe(true);
		}
		// #f2f4f9 is oklch(0.968 0.006 262), the light theme's --color-canvas.
		expect(manifest.theme_color).toBe("#f2f4f9");
		expect(html).toContain(`content="${manifest.theme_color}"`);
	});

	it("keeps the PNG and ICO fallbacks at their sizes", () => {
		const png = readFileSync(publicFile("apple-touch-icon.png"));
		expect([png.readUInt32BE(16), png.readUInt32BE(20)]).toEqual([180, 180]);
		const ico = readFileSync(publicFile("favicon.ico"));
		expect([ico[6], ico[7]]).toEqual([32, 32]);
	});
});
