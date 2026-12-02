<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { dndzone } from 'svelte-dnd-action';
	import { toast } from 'svelte-sonner';
	import {
		deleteAlbum,
		getAlbumImages,
		pullAlbum,
		rawImageUrl,
		reorderImages,
		uploadImages,
		type Image
	} from '#lib/api.ts';
	import { confirm } from '#lib/confirm.svelte.ts';
	import { imageFiles, showError } from '#lib/format.ts';
	import AddImagesDialog from '#lib/components/AddImagesDialog.svelte';
	import ImageModal from '#lib/components/ImageModal.svelte';

	let album = $derived(page.params.album ?? '');
	let images = $state<Image[]>([]);
	let loaded = $state(false);
	let version = $state(0);
	let openIndex = $state<number | null>(null);
	let adding = $state(false);
	let pulling = $state(false);
	let uploading = $state(0);
	let draggingFiles = $state(false);

	async function load() {
		try {
			images = await getAlbumImages(album);
			loaded = true;
		} catch (err) {
			showError(err);
		}
	}

	function reload() {
		version++;
		load();
	}

	$effect(() => {
		album;
		loaded = false;
		openIndex = null;
		load();
	});

	async function saveOrder() {
		try {
			await reorderImages(album, images.map((i) => i.id));
		} catch (err) {
			showError(err);
			await load();
		}
	}

	async function pull() {
		pulling = true;
		try {
			const r = await pullAlbum(album);
			const msg = `pulled ${r.pulled} · skipped ${r.skipped} · failed ${r.failed.length}`;
			if (r.failed.length) toast.warning(msg);
			else toast.success(msg);
			await load();
		} catch (err) {
			showError(err);
		} finally {
			pulling = false;
		}
	}

	async function removeAlbum() {
		const body = `All ${images.length} images, their links and view stats will be deleted.`;
		if (!(await confirm(`Delete album "${album}"?`, 'Delete album', body))) return;
		try {
			await deleteAlbum(album);
			toast.success('album deleted');
			goto('/');
		} catch (err) {
			showError(err);
		}
	}

	async function dropFiles(e: DragEvent) {
		e.preventDefault();
		draggingFiles = false;
		const files = imageFiles(e.dataTransfer?.files);
		if (files.length === 0 || uploading) return;
		uploading = files.length;
		try {
			await uploadImages(album, files);
			toast.success(`uploaded ${files.length} image${files.length === 1 ? '' : 's'}`);
			await load();
		} catch (err) {
			showError(err, 'upload too big or invalid');
		} finally {
			uploading = 0;
		}
	}

	function hasFiles(e: DragEvent) {
		return e.dataTransfer?.types.includes('Files') ?? false;
	}
</script>

<svelte:window
	ondragover={(e) => {
		if (!hasFiles(e)) return;
		// otherwise the browser opens the dropped file and leaves the dashboard
		e.preventDefault();
		if (!adding) draggingFiles = true;
	}}
	ondragleave={(e) => {
		// relatedTarget is null only when the drag leaves the window
		if (!e.relatedTarget) draggingFiles = false;
	}}
	ondrop={(e) => {
		if (!hasFiles(e)) return;
		e.preventDefault();
		if (!adding) dropFiles(e);
	}}
/>

<div class="mb-6 flex flex-wrap items-center justify-between gap-4">
	<div class="min-w-0">
		<a href="/" class="text-sm text-muted hover:text-fg">← Albums</a>
		<h1 class="truncate text-2xl font-semibold tracking-tight">{album}</h1>
		{#if loaded}
			<div class="text-sm text-muted">
				{images.length} image{images.length === 1 ? '' : 's'} ·
				{images.filter((i) => i.local).length} local
			</div>
		{/if}
	</div>
	<div class="flex flex-wrap gap-2">
		<button class="btn" onclick={reload}>Refresh</button>
		<button class="btn" onclick={pull} disabled={pulling}>{pulling ? 'Pulling…' : 'Pull'}</button>
		<button class="btn btn-danger" onclick={removeAlbum} disabled={!images.length}>
			Delete album
		</button>
		<button class="btn btn-primary" onclick={() => (adding = true)} disabled={uploading > 0}>
			{uploading ? `Uploading ${uploading} file${uploading === 1 ? '' : 's'}…` : 'Add images'}
		</button>
	</div>
</div>

{#if loaded && images.length === 0}
	<div class="card px-6 py-16 text-center text-muted">
		This album is empty. Drop images anywhere or use Add images.
	</div>
{/if}

<div
	class="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6"
	use:dndzone={{
		items: images,
		flipDurationMs: 150,
		dropTargetStyle: {}
	}}
	onconsider={(e) => (images = e.detail.items)}
	onfinalize={(e) => {
		images = e.detail.items;
		saveOrder();
	}}
>
	{#each images as img, i (img.id)}
		<button
			class="card group relative block aspect-square overflow-hidden transition-colors hover:border-muted"
			onclick={() => (openIndex = i)}
		>
			<img
				src="{rawImageUrl(img.id)}?v={version}"
				alt={img.id}
				loading="lazy"
				draggable="false"
				class="h-full w-full object-cover"
			/>
			<div
				class="absolute inset-x-0 bottom-0 flex items-center justify-between bg-gradient-to-t from-black/80 to-transparent px-2 pt-6 pb-1.5 text-xs"
			>
				<span
					class="rounded px-1.5 py-0.5 {img.local
						? 'bg-ok/20 text-ok'
						: 'bg-raised/80 text-muted'}">{img.local ? 'local' : 'remote'}</span
				>
				<span class="tabular-nums">{img.views} views</span>
			</div>
		</button>
	{/each}
</div>

{#if draggingFiles}
	<div
		class="pointer-events-none fixed inset-0 z-40 flex items-center justify-center border-4 border-dashed border-accent bg-bg/80 text-lg font-medium"
	>
		Drop to upload to {album}
	</div>
{/if}

<AddImagesDialog bind:open={adding} {album} onadded={() => load()} />
<ImageModal {album} {images} bind:index={openIndex} {version} onchange={reload} />
