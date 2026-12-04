// Renders public/favicon.ico (32 px) and public/apple-touch-icon.png (180 px) from public/favicon.svg (the source),
// with the Chromium that Playwright already installed: no new dependency. Run it with `make gen-icons`.
import { readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { chromium } from "@playwright/test";

const publicDir = join(dirname(fileURLToPath(import.meta.url)), "..", "public");
const svg = readFileSync(join(publicDir, "favicon.svg"), "utf8");
// The light theme's canvas (--color-canvas), for the touch icon: iOS paints transparent pixels black.
const canvas = "#f2f4f9";

const browser = await chromium.launch();
try {
	const page = await browser.newPage({ colorScheme: "light" });
	async function render(size, padding, background) {
		await page.setViewportSize({ width: size, height: size });
		const inner = size - 2 * padding;
		await page.setContent(
			`<body style="margin:0;background:${background ?? "transparent"};display:grid;place-items:center;width:${size}px;height:${size}px">${svg.replace("<svg ", `<svg style="width:${inner}px;height:${inner}px" `)}</body>`,
		);
		return page.screenshot({ omitBackground: !background });
	}
	const png32 = await render(32, 0, null);
	// An ICO file whose single image is a PNG.
	const header = Buffer.alloc(22);
	header.writeUInt16LE(1, 2); // type: icon
	header.writeUInt16LE(1, 4); // one image
	header[6] = 32;
	header[7] = 32;
	header.writeUInt16LE(1, 10); // colour planes
	header.writeUInt16LE(32, 12); // bits per pixel
	header.writeUInt32LE(png32.length, 14); // image size
	header.writeUInt32LE(22, 18); // image offset
	writeFileSync(join(publicDir, "favicon.ico"), Buffer.concat([header, png32]));
	writeFileSync(join(publicDir, "apple-touch-icon.png"), await render(180, 32, canvas));
} finally {
	await browser.close();
}
