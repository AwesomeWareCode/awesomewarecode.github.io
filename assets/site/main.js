import { serveFunnyBites, handleMissingImages } from "./comics.js";
import { readPage } from "./files.js";
import { renderMarkdown } from "./markdown.js";

async function content(pathname) {
	if (pathname === "/") return await readPage("index");

	const page = decodeURIComponent(pathname).slice(1).replace(/\/$/, "");
	return await serveFunnyBites(page)
		?? await readPage(page)
		?? await readPage(`${page}/index`)
		?? await readPage("404");
}

export async function buildPage(pathname) {
	const [nav, body] = await Promise.all([
		readPage("header"),
		content(pathname).catch((err) => {
			console.error(err);
			return readPage("500");
		}),
	]);
	return `<html>
	<head>
		<link rel="preconnect" href="https://fonts.googleapis.com">
		<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
		<link href="https://fonts.googleapis.com/css2?family=Ubuntu:wght@400;700&display=swap" rel="stylesheet">
		<link rel="stylesheet" href="/assets/style.css" type="text/css">
		<script src="/assets/script.js" type="text/javascript"></script>
	</head>
	<body bgcolor='#212121'>
		<span id='header'>${renderMarkdown(nav ?? "")}
			<span id='mobile'>
			</span>
			<span id='mobile_test'></span>
		</span>
		<span class='content'>${renderMarkdown(body ?? "")}		</span>
	</body>
</html>`;
}

async function main() {
	const loaded = document.readyState === "complete"
		|| new Promise((resolve) => window.addEventListener("load", resolve, { once: true }));
	const html = await buildPage(location.pathname);
	await loaded;

	replaceDocumentRunningScripts(html);
}

function replaceDocumentRunningScripts(html) {
	document.open();
	handleMissingImages(document);
	document.write(html);
	document.close();
}

if (typeof document !== "undefined") main();
