import { describe, expect, it } from "vitest";
import { looksLikeLog } from "../looks-like-log";

const iso = [
	"2026-12-20T10:21:03Z hub-server starting",
	"2026-12-20T10:21:04Z listening on :8080",
	"2026-12-20T10:21:05Z connected to postgres",
	"2026-12-20T10:21:06Z ready",
].join("\n");

const plain = (text: string, html?: string) => ({ text, html });

describe("looksLikeLog", () => {
	const logs: [string, string][] = [
		["ISO timestamps", iso],
		["a space between date and time", iso.replaceAll("T", " ").replaceAll("Z", "")],
		["bare times", "10:21:03 a\n10:21:04 b\n10:21:05 c\n10:21:06 d"],
		[
			"syslog timestamps",
			"Dec 20 10:21:03 host a\nDec 20 10:21:04 host b\nDec  5 10:21:05 host c\nDec 20 10:21:06 host d",
		],
		[
			"timestamps in brackets",
			"[2026-12-20 10:21] a\n[2026-12-20 10:22] b\n[2026-12-20 10:23] c\n[2026-12-20 10:24] d",
		],
		["levels", "INFO starting\nWARN slow\nERROR failed\nDEBUG trace on"],
		["levels in brackets", "[INFO] a\n[WARNING] b\n[ERROR] c\n[FATAL] d"],
		[
			"level=… pairs",
			'level=info msg="a"\nlevel=warn msg="b"\nlevel=error msg="c"\nlevel=debug msg="d"',
		],
		[
			"a Python traceback",
			'Traceback (most recent call last):\n  File "x.py", line 3, in <module>\n  File "y.py", line 9, in f\n  File "z.py", line 1, in g\nValueError: nope',
		],
		[
			"a JavaScript stack",
			"Error: boom\n    at a (file.js:12:5)\n    at b (file.js:20:1)\n    at c (file.js:30:2)\n    at d (file.js:4:4)",
		],
		[
			"a Go panic",
			"panic: nil pointer\n\ngoroutine 12 [running]:\nmain.f()\n\tpkg/file.go:44 +0x1d\n\tpkg/other.go:12 +0x2a\nexit status 2",
		],
		["logfmt pairs", "a=1 b=2 c=3\nd=4 e=5 f=6\ng=7 h=8 i=9\nj=1 k=2 l=3"],
		[
			"blank lines do not count",
			`${iso.split("\n").slice(0, 2).join("\n")}\n\n\n${iso.split("\n").slice(2).join("\n")}`,
		],
		["60% of the lines are enough", `${iso}\nsome continuation line`],
	];
	for (const [name, text] of logs) {
		it(`is true for ${name}`, () => {
			expect(looksLikeLog(plain(text))).toBe(true);
		});
	}

	const notLogs: [string, string][] = [
		["fewer than four lines", iso.split("\n").slice(0, 3).join("\n")],
		["a sentence", "Let us ship it on Monday, after the review."],
		["a list", "- one\n- two\n- three\n- four"],
		[
			"a paragraph in lines",
			"This is a long\nparagraph that wraps\nat eighty columns\nlike an email does",
		],
		[
			"less than 60% matching",
			`${iso.split("\n").slice(0, 2).join("\n")}\nplain text\nmore plain text\neven more plain text`,
		],
		["a level word in the middle", "the INFO page\nthe WARN page\nthe ERROR page\nthe DEBUG page"],
		["two key=value pairs per line", "a=1 b=2\nc=3 d=4\ne=5 f=6\ng=7 h=8"],
		["Markdown that already has a fence", `${iso}\n\`\`\`go\nfmt.Println()\n\`\`\``],
		["a tilde fence", `${iso}\n~~~\nx\n~~~`],
		["an indented fence", `${iso}\n   \`\`\`\nx`],
		["the empty string", ""],
	];
	for (const [name, text] of notLogs) {
		it(`is false for ${name}`, () => {
			expect(looksLikeLog(plain(text))).toBe(false);
		});
	}

	describe("the clipboard's HTML", () => {
		it("is plain when it has only divs, spans, pre and br (a terminal, an editor)", () => {
			const html = "<meta charset='utf-8'><div><span>a</span><br><pre>b</pre></div>";
			expect(looksLikeLog(plain(iso, html))).toBe(true);
		});
		for (const tag of ["p", "h1", "h3", "ul", "ol", "li", "table", "blockquote", "a"]) {
			it(`is rich text when it has a <${tag}>: copied from a rendered page`, () => {
				expect(looksLikeLog(plain(iso, `<div><${tag}>x</${tag}></div>`))).toBe(false);
			});
		}
		it("reads a tag with attributes and in capitals", () => {
			expect(looksLikeLog(plain(iso, '<P class="x">a</P>'))).toBe(false);
			expect(looksLikeLog(plain(iso, '<a href="https://x.y">a</a>'))).toBe(false);
		});
		it("does not mistake a tag that only starts like one", () => {
			expect(looksLikeLog(plain(iso, "<pre>a</pre><abbr>b</abbr><param>c</param>"))).toBe(true);
		});
	});
});
