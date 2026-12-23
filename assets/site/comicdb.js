export async function readComics() {
	const worker = new Worker("/assets/vendor/worker.sql-wasm-inline.js");
	try {
		await request(worker, { action: "open", buffer: await fetchDatabase() });
		const { results: [{ values: rows }] } = await request(worker, { action: "exec", sql: "select number, image, custom, wide, date from comics order by number" });
		return rows.map(([number, image, custom, wide, date]) => ({
			number,
			image,
			custom: custom !== 0,
			wide: wide !== 0,
			date: parseUTCDate(date),
		}));
	} finally {
		worker.terminate();
	}
}

function request(worker, message) {
	return new Promise((resolve, reject) => {
		worker.onmessage = ({ data }) => {
			if (data.error) {
				reject(new Error(`comics.db: ${data.error}`));
			} else {
				resolve(data);
			}
		};
		worker.onerror = () => reject(new Error("the SQLite worker failed to load"));
		worker.postMessage(message);
	});
}

async function fetchDatabase() {
	const res = await fetch("/comics.db", { cache: "no-cache" });
	if (!res.ok) throw new Error(`comics.db: ${res.status}`);
	return await res.arrayBuffer();
}

function parseUTCDate(s) {
	const isValid = /^\d{4}-\d\d-\d\d \d\d:\d\d$/.test(s);
	if (isValid) {
		return new Date(`${s.replace(" ", "T")}:00Z`);
	} else {
		return new Date(NaN);
	}
}
