<script lang="ts">
	import { Dialog, Tooltip } from 'bits-ui';
	import { toast } from 'svelte-sonner';
	import {
		deleteImage,
		getAssetStats,
		rawImageUrl,
		replaceImage,
		type AssetStats,
		type Image,
		type ReferrerView
	} from '#lib/api.ts';
	import { confirm } from '#lib/confirm.svelte.ts';
	import { fullDate, imageFiles, publicLink, showError, timeAgo } from '#lib/format.ts';
	import { info } from '#lib/info.svelte.ts';
	import { sortRows, toggleSort, type SortState } from '#lib/sort.ts';
	import SortTh from '#lib/components/SortTh.svelte';

	type Props = {
		album: string;
		images: Image[];
		// index of the open image, null when closed
		index: number | null;
		// bumped by the parent to reload image files
		version: number;
		onchange: () => void;
	};

	let { album, images, index = $bindable(), version, onchange }: Props = $props();

	let image = $derived(index === null ? undefined : images[index]);
	let stats = $state<AssetStats | null>(null);
	let fileInput = $state<HTMLInputElement>();
	let sort = $state<SortState<keyof ReferrerView>>({ key: 'count', desc: true });
	let referrers = $derived(stats ? sortRows(stats.referrers, sort, 'domain') : []);

	const columns: { key: keyof ReferrerView; label: string; align: 'text-left' | 'text-right' }[] = [
		{ key: 'domain', label: 'Domain', align: 'text-left' },
		{ key: 'count', label: 'Views', align: 'text-right' },
		{ key: 'first_seen', label: 'First seen', align: 'text-left' },
		{ key: 'last_seen', label: 'Last seen', align: 'text-left' }
	];

	$effect(() => {
		if (!image) return;
		const id = image.id;
		stats = null;
		getAssetStats(id)
			.then((s) => {
				if (image?.id === id) stats = s;
			})
			.catch(showError);
	});

	function step(delta: number) {
		if (index === null || images.length === 0) return;
		index = (index + delta + images.length) % images.length;
	}

	function onkeydown(e: KeyboardEvent) {
		if (e.key === 'ArrowLeft') step(-1);
		if (e.key === 'ArrowRight') step(1);
	}

	async function copyLink() {
		if (!image) return;
		try {
			await navigator.clipboard.writeText(publicLink(info.publicUrl, image.id, image.contentType));
			toast.success('link copied');
		} catch (err) {
			showError(err, 'could not copy link');
		}
	}

	async function replace(e: Event & { currentTarget: HTMLInputElement }) {
		const [file] = imageFiles(e.currentTarget.files);
		e.currentTarget.value = '';
		if (!image || !file) return;
		if (!(await confirm('Replace this image?', 'Replace', 'The link and view stats stay the same.')))
			return;
		try {
			await replaceImage(album, image.id, file);
			toast.success('image replaced');
			onchange();
		} catch (err) {
			showError(err, 'upload too big or invalid');
		}
	}

	async function remove() {
		if (!image) return;
		if (!(await confirm('Delete this image?', 'Delete', 'Its link stops working and its view stats are lost.')))
			return;
		try {
			await deleteImage(album, image.id);
			toast.success('image deleted');
			// the list shrinks after onchange; stay on the same slot, or close if it was the last one
			if (images.length <= 1) index = null;
			else if (index === images.length - 1) index = index - 1;
			onchange();
		} catch (err) {
			showError(err);
		}
	}
</script>

<Dialog.Root
	open={index !== null}
	onOpenChange={(open) => {
		if (!open) index = null;
	}}
>
	<Dialog.Portal>
		<Dialog.Overlay class="fixed inset-0 z-50 bg-black/80" />
		<Dialog.Content
			class="card fixed top-1/2 left-1/2 z-50 flex max-h-[calc(100dvh-2rem)] w-[calc(100%-2rem)] max-w-7xl -translate-x-1/2 -translate-y-1/2 flex-col overflow-y-auto md:flex-row"
			{onkeydown}
		>
			{#if image}
				<div class="relative shrink-0 md:w-[min(48rem,calc(100dvh-2rem),55%)]">
					<img
						src="{rawImageUrl(image.id)}?v={version}"
						alt={image.id}
						class="aspect-square w-full bg-bg object-contain"
					/>
					{#if images.length > 1}
						<button
							class="btn absolute top-1/2 left-2 h-10 w-10 -translate-y-1/2 bg-raised/80 p-0"
							aria-label="Previous image"
							onclick={() => step(-1)}
						>
							<svg viewBox="0 0 24 24" class="h-5 w-5" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
								<path d="m15 18-6-6 6-6" />
							</svg>
						</button>
						<button
							class="btn absolute top-1/2 right-2 h-10 w-10 -translate-y-1/2 bg-raised/80 p-0"
							aria-label="Next image"
							onclick={() => step(1)}
						>
							<svg viewBox="0 0 24 24" class="h-5 w-5" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
								<path d="m9 18 6-6-6-6" />
							</svg>
						</button>
					{/if}
				</div>

				<div class="flex min-w-0 flex-1 flex-col gap-5 p-5">
					<div class="flex items-start justify-between gap-3">
						<div class="min-w-0">
							<Dialog.Title class="truncate font-mono text-sm">{image.id}</Dialog.Title>
							<div class="mt-1 text-xs text-muted">
								{index! + 1} of {images.length} · {image.local ? 'local' : 'remote'}
								{#if image.contentType}· {image.contentType}{/if}
							</div>
						</div>
						<Dialog.Close class="btn" aria-label="Close">✕</Dialog.Close>
					</div>

					<div class="flex flex-wrap gap-2">
						<Tooltip.Root disabled={!!info.publicUrl}>
							<Tooltip.Trigger>
								{#snippet child({ props })}
									<span {...props}>
										<button class="btn btn-primary" disabled={!info.publicUrl} onclick={copyLink}>
											Copy link
										</button>
									</span>
								{/snippet}
							</Tooltip.Trigger>
							<Tooltip.Portal>
								<Tooltip.Content
									class="z-50 rounded-md border border-line bg-raised px-2 py-1 text-xs"
									sideOffset={6}
								>
									Set PUBLIC_URL to copy links
								</Tooltip.Content>
							</Tooltip.Portal>
						</Tooltip.Root>
						<button class="btn" onclick={() => fileInput?.click()}>Replace file</button>
						<button class="btn btn-danger" onclick={remove}>Delete</button>
						<input
							bind:this={fileInput}
							type="file"
							accept="image/*"
							class="hidden"
							onchange={replace}
						/>
					</div>

					<div>
						<div class="text-3xl font-semibold tabular-nums">
							{stats?.total ?? image.views}
						</div>
						<div class="text-xs text-muted">total views</div>
					</div>

					<div class="min-h-0 flex-1">
						<h3 class="mb-2 text-sm font-medium">Views by referrer</h3>
						{#if stats && stats.referrers.length === 0}
							<p class="text-sm text-muted">No views yet.</p>
						{:else if stats}
							<div class="overflow-x-auto rounded-lg border border-line">
								<table class="w-full text-sm">
									<thead class="bg-raised text-left text-xs text-muted">
										<tr>
											{#each columns as col (col.key)}
												<SortTh
													label={col.label}
													align={col.align}
													active={sort.key === col.key}
													desc={sort.desc}
													onclick={() => (sort = toggleSort(sort, col.key, col.key === 'domain'))}
												/>
											{/each}
										</tr>
									</thead>
									<tbody>
										{#each referrers as r (r.domain)}
											<tr class="border-t border-line">
												<td class="px-3 py-2 break-all">{r.domain}</td>
												<td class="px-3 py-2 text-right tabular-nums">{r.count}</td>
												<td class="px-3 py-2 whitespace-nowrap text-muted" title={fullDate(r.first_seen)}>
													{timeAgo(r.first_seen)}
												</td>
												<td class="px-3 py-2 whitespace-nowrap text-muted" title={fullDate(r.last_seen)}>
													{timeAgo(r.last_seen)}
												</td>
											</tr>
										{/each}
									</tbody>
								</table>
							</div>
						{:else}
							<p class="text-sm text-muted">Loading…</p>
						{/if}
					</div>
				</div>
			{/if}
		</Dialog.Content>
	</Dialog.Portal>
</Dialog.Root>
