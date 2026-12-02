import { toast } from 'svelte-sonner';
import { ApiError } from './api.ts';

const extensions: Record<string, string> = {
	'image/jpeg': 'jpg',
	'image/png': 'png',
	'image/gif': 'gif',
	'image/webp': 'webp',
	'image/avif': 'avif',
	'image/svg+xml': 'svg'
};

export function publicLink(publicUrl: string, id: string, contentType?: string): string {
	const ext = extensions[contentType?.split(';')[0] ?? ''];
	const base = publicUrl.replace(/\/$/, '');
	const path = `${base}/assets/${encodeURIComponent(id)}`;
	return ext ? `${path}.${ext}` : path;
}

// timestamps from the API are unix seconds; 0 means never
export function timeAgo(unix: number): string {
	if (!unix) return 'never';
	const secs = Math.floor(Date.now() / 1000) - unix;
	if (secs < 60) return 'just now';
	const units: [number, string][] = [
		[86400 * 365, 'y'],
		[86400 * 30, 'mo'],
		[86400, 'd'],
		[3600, 'h'],
		[60, 'm']
	];
	for (const [size, label] of units) {
		if (secs >= size) return `${Math.floor(secs / size)}${label} ago`;
	}
	return 'just now';
}

export function fullDate(unix: number): string {
	return unix ? new Date(unix * 1000).toLocaleString() : 'never';
}

export function imageFiles(files: FileList | File[] | null | undefined): File[] {
	return Array.from(files ?? []).filter((f) => f.type.startsWith('image/'));
}

export function showError(err: unknown, fallback = 'something went wrong') {
	if (err instanceof ApiError && err.status === 400) {
		toast.error(fallback);
	} else {
		toast.error(err instanceof Error ? err.message : fallback);
	}
	console.error(err);
}
