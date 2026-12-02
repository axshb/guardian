<script lang="ts">
	import { goto } from '$app/navigation';
	import { dndzone } from 'svelte-dnd-action';
	import { getAlbums, rawImageUrl, reorderAlbums, type Album } from '#lib/api.ts';
	import { showError } from '#lib/format.ts';
	import AddImagesDialog from '#lib/components/AddImagesDialog.svelte';

	// dndzone needs an `id` on every item
	let albums = $state<(Album & { id: string })[]>([]);
	let loaded = $state(false);
	let creating = $state(false);

	async function load() {
		try {
			albums = (await getAlbums()).map((a) => ({ ...a, id: a.album }));
			loaded = true;
		} catch (err) {
			showError(err);
		}
	}

	async function saveOrder() {
		try {
			await reorderAlbums(albums.map((a) => a.album));
		} catch (err) {
			showError(err);
			await load();
		}
	}

	load();
</script>

<div class="mb-6 flex items-center justify-between gap-4">
	<h1 class="text-2xl font-semibold tracking-tight">Albums</h1>
	<div class="flex gap-2">
		<button class="btn" onclick={load}>Refresh</button>
		<button class="btn btn-primary" onclick={() => (creating = true)}>New album</button>
	</div>
</div>

{#if loaded && albums.length === 0}
	<div class="card px-6 py-16 text-center text-muted">
		No albums yet. Create one to upload or import images.
	</div>
{/if}

<div
	class="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5"
	use:dndzone={{
		items: albums,
		flipDurationMs: 150,
		dropTargetStyle: {}
	}}
	onconsider={(e) => (albums = e.detail.items)}
	onfinalize={(e) => {
		albums = e.detail.items;
		saveOrder();
	}}
>
	{#each albums as a (a.id)}
		<a
			href="/albums/{encodeURIComponent(a.album)}"
			class="card group block overflow-hidden transition-colors hover:border-muted"
		>
			<div class="aspect-square bg-bg">
				{#if a.cover}
					<img
						src={rawImageUrl(a.cover)}
						alt=""
						loading="lazy"
						draggable="false"
						class="h-full w-full object-cover"
					/>
				{/if}
			</div>
			<div class="p-3">
				<div class="truncate font-medium">{a.album}</div>
				<div class="mt-0.5 text-xs text-muted">
					{a.count} image{a.count === 1 ? '' : 's'} · {a.localCount}/{a.count} local
				</div>
			</div>
		</a>
	{/each}
</div>

<AddImagesDialog
	bind:open={creating}
	onadded={(album) => goto(`/albums/${encodeURIComponent(album)}`)}
/>
