export type Album = {
	album: string;
	count: number;
	localCount: number;
	cover?: string;
	coverContentType?: string;
	position: number;
};

export type Image = {
	id: string;
	views: number;
	position: number;
	contentType?: string;
	local: boolean;
};

export type ReferrerView = {
	domain: string;
	count: number;
	first_seen: number;
	last_seen: number;
};

export type AssetStats = {
	total: number;
	referrers: ReferrerView[];
};

export type Referrer = {
	domain: string;
	banned: boolean;
	lastSeen: number;
	totalViews: number;
	albums: { album: string; images: { id: string; views: number; lastSeen: number }[] }[];
};

export type PullResult = { pulled: number; skipped: number; failed: string[] };

export class ApiError extends Error {
	constructor(
		public status: number,
		message: string
	) {
		super(message);
	}
}

async function request(method: string, path: string, body?: unknown): Promise<Response> {
	const init: RequestInit = { method };
	if (body instanceof FormData) {
		init.body = body;
	} else if (body !== undefined) {
		init.body = JSON.stringify(body);
		init.headers = { 'Content-Type': 'application/json' };
	}
	const res = await fetch(path, init);
	if (!res.ok) {
		throw new ApiError(res.status, (await res.text()).trim() || res.statusText);
	}
	return res;
}

async function getJSON<T>(path: string): Promise<T> {
	return (await request('GET', path)).json();
}

const enc = encodeURIComponent;

export function rawImageUrl(id: string): string {
	return `/api/images/${enc(id)}/raw`;
}

export async function getInfo(): Promise<{ publicUrl: string }> {
	return getJSON('/api/info');
}

export async function getAlbums(): Promise<Album[]> {
	return getJSON('/api/albums');
}

export async function reorderAlbums(ids: string[]): Promise<void> {
	await request('PUT', '/api/albums/reorder', { ids });
}

export async function importImages(album: string, urls: string[]): Promise<void> {
	await request('POST', '/api/albums', { album, urls });
}

export async function deleteAlbum(album: string): Promise<void> {
	await request('DELETE', `/api/albums/${enc(album)}`);
}

export async function getAlbumImages(album: string): Promise<Image[]> {
	return getJSON(`/api/albums/${enc(album)}/images`);
}

export async function reorderImages(album: string, ids: string[]): Promise<void> {
	await request('PUT', `/api/albums/${enc(album)}/reorder`, { ids });
}

export async function pullAlbum(album: string): Promise<PullResult> {
	return (await request('POST', `/api/albums/${enc(album)}/pull`)).json();
}

export async function uploadImages(album: string, files: File[]): Promise<void> {
	const form = new FormData();
	for (const f of files) form.append('files', f);
	await request('POST', `/api/albums/${enc(album)}/upload`, form);
}

export async function replaceImage(album: string, id: string, file: File): Promise<void> {
	const form = new FormData();
	form.append('file', file);
	await request('PUT', `/api/albums/${enc(album)}/images/${enc(id)}`, form);
}

export async function deleteImage(album: string, id: string): Promise<void> {
	await request('DELETE', `/api/albums/${enc(album)}/images/${enc(id)}`);
}

export async function getAssetStats(id: string): Promise<AssetStats> {
	return getJSON(`/api/assets/${enc(id)}/stats`);
}

export async function getReferrers(): Promise<{ domains: Referrer[]; redirectImage: string }> {
	return getJSON('/api/referrers');
}

export async function setRedirectImage(url: string): Promise<void> {
	await request('POST', '/api/referrers/set-redirect', { url });
}

export async function setBanned(domain: string, banned: boolean): Promise<void> {
	await request('POST', banned ? '/api/referrers/ban' : '/api/referrers/unban', { domain });
}

export async function forgetDomain(domain: string): Promise<void> {
	await request('POST', '/api/referrers/forget', { domain });
}
