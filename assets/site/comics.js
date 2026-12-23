import { readComics } from "./comicdb.js";
import { exists, readPage } from "./files.js";

const isOut = (comic) => comic.date <= Date.now();

export async function serveFunnyBites(page) {
	const match = /^funnybites(?:\/([+-]?\d+)?)?$/.exec(page);
	if (!match) return null;

	const comics = await readComics();
	const released = comics.filter(isOut);
	if (match[1] === undefined) return funnyBitesIndex(released);

	const number = Number(match[1]);
	const comic = comics.find((c) => c.number === number);
	if (!comic) return null;
	const hidden = !await ifOut(comic);
	if (hidden) return await readPage("404");

	if (comic.custom) {
		const custom = await readPage(`funnybites/${number}`) ?? await readPage(`funnybites/${number}/index`);
		if (custom === null) return `pages/funnybites/${number}/index.md: no such file`;
		return await disableScheduledNext(custom, comics);
	}

	const immediatelyAfter = comics.find((c) => c.number > number);
	const [prev, next] = await Promise.all([
		previous(released, comic),
		ifOut(immediatelyAfter),
	]);
	return funnyBitesPage(comic, prev, next);
}

async function ifOut(comic) {
	if (comic && isOut(comic) && await exists(comic.image)) {
		return comic;
	} else {
		return null;
	}
}

async function previous(released, comic) {
	for (const c of released.filter((c) => c.number < comic.number).reverse()) {
		if (await exists(c.image)) return c;
	}
	return null;
}

async function disableScheduledNext(page, comics) {
	const link = /<a class="btn next" href="\/funnybites\/(\d+)\/?">Next<\/a>/g;
	for (const [button, number] of page.matchAll(link)) {
		const comic = comics.find((c) => c.number === Number(number));
		if (comic && !await ifOut(comic)) {
			page = page.replaceAll(button, `<a class="btn disabled next">Next</a>`);
		}
	}
	return page;
}

const isoDate = (date) => date.toISOString().slice(0, 10);

function uploadedLabel(date) {
	if (date.getUTCFullYear() === 2022) {
		return "<2023";
	} else {
		return isoDate(date);
	}
}

function navButton(comic, side, label) {
	if (comic) {
		return `<a class="btn ${side}" href="/funnybites/${comic.number}">${label}</a>`;
	} else {
		return `<a class="btn disabled ${side}">${label}</a>`;
	}
}

function comicImage(comic) {
	if (comic.wide) {
		return `<img src="${comic.image}" class="wide_shot" alt="Comic">`;
	} else {
		return `<img src="${comic.image}" alt="Comic">`;
	}
}

function funnyBitesPage(c, prev, next) {
	return `<nav>
    ${navButton(prev, "back", "Back")}
    ${navButton(next, "next", "Next")}
</nav>
<meta property="og:title" content="Funny Wars Issue ${c.number}" />
<meta property="og:type" content="website" />
<meta property="og:url" content="https://funnywa.rs" />
<meta property="og:image" content="https://funnywa.rs${c.image}" />
<meta name="twitter:card" content="summary_large_image"/>
${comicImage(c)}

<center><i>Posted ${uploadedLabel(c.date)}</i></center>
`;
}

const thumbnail = (number) => `/assets/bites/thumbnail_${number}.png`;

const fullImageByThumbnail = new Map();

function funnyBitesIndex(comics) {
	let page = "<center>\n";
	let year = 0;
	for (const c of [...comics].reverse()) {
		if (c.date.getUTCFullYear() !== year) {
			let classes;
			if (year === 0) {
				classes = "bites recent";
			} else {
				classes = "bites";
				page += "</span>\n";
			}
			year = c.date.getUTCFullYear();
			page += `\n# ${year}\n\n<span class='${classes}'>\n`;
		}
		fullImageByThumbnail.set(thumbnail(c.number), c.image);
		page += `    <span class='preview'>
      [![Bite ${c.number}](${thumbnail(c.number)})](/funnybites/${c.number})
      <span class='number'>${c.number}</span>
    </span>
`;
	}
	if (year !== 0) page += "</span>\n";
	return page + "\n</center>\n";
}

export function handleMissingImages(document) {
	document.addEventListener("error", ({ target }) => {
		if (!target.matches?.(".bites .preview img")) return;
		const full = fullImageByThumbnail.get(target.getAttribute("src"));
		if (full) target.src = full;
		else target.closest(".preview").remove();
	}, true);
}
