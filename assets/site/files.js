export async function readPage(name) {
	const res = await fetch(`/pages/${name.split("/").map(encodeURIComponent).join("/")}.md`, { cache: "no-cache" });
	if (res.status === 404) return null;
	if (!res.ok) throw new Error(`${res.url}: ${res.status}`);
	return await res.text();
}

export async function exists(path) {
	return (await fetch(path, { method: "HEAD" })).ok;
}
