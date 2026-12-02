<script lang="ts">
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { Switch } from 'bits-ui';
	import {
		getReferrers,
		setRedirectImage,
		setBanned,
		forgetDomain,
		rawImageUrl,
		type Referrer
	} from '#lib/api.ts';
	import { timeAgo, fullDate, showError } from '#lib/format.ts';
	import { confirm } from '#lib/confirm.svelte.ts';
	import { sortRows, toggleSort, type SortState } from '#lib/sort.ts';
	import SortTh from '#lib/components/SortTh.svelte';

	type SortKey = 'domain' | 'totalViews' | 'lastSeen' | 'banned';

	let domains = $state<Referrer[]>([]);
	let redirectImage = $state('');
	let url = $state('');
	let loaded = $state(false);
	let loading = $state(false);
	let search = $state('');
	let sort = $state<SortState<SortKey>>({ key: 'lastSeen', desc: true });
	let expanded = $state<Record<string, boolean>>({});

	const columns: { key: SortKey; label: string; align: 'text-left' | 'text-right' | 'text-center' }[] = [
		{ key: 'domain', label: 'Domain', align: 'text-left' },
		{ key: 'totalViews', label: 'Views', align: 'text-right' },
		{ key: 'lastSeen', label: 'Last seen', align: 'text-right' },
		{ key: 'banned', label: 'Banned', align: 'text-center' }
	];

	let visible = $derived(
		sortRows(
			domains.filter((d) => d.domain.toLowerCase().includes(search.trim().toLowerCase())),
			sort,
			'domain'
		)
	);

	onMount(async () => {
		await load();
		url = redirectImage;
	});

	async function load() {
		loading = true;
		try {
			const data = await getReferrers();
			domains = data.domains;
			redirectImage = data.redirectImage;
			loaded = true;
		} catch (err) {
			showError(err, 'could not load referrers');
		} finally {
			loading = false;
		}
	}

	async function saveRedirect(value: string) {
		try {
			await setRedirectImage(value);
			toast.success(value ? 'Redirect image saved' : 'Redirect image cleared');
			url = value;
		} catch (err) {
			showError(err, 'could not save redirect image');
		}
		await load();
	}

	async function toggleBan(d: Referrer, banned: boolean) {
		d.banned = banned;
		try {
			await setBanned(d.domain, banned);
			toast.success(`${d.domain} ${banned ? 'banned' : 'unbanned'}`);
		} catch (err) {
			showError(err, 'could not update ban');
		}
		await load();
	}

	async function forget(d: Referrer) {
		const ok = await confirm(
			`Forget ${d.domain}?`,
			'Forget',
			'Removes its ban status. View stats are kept.'
		);
		if (!ok) return;
		try {
			await forgetDomain(d.domain);
			toast.success(`${d.domain} forgotten`);
		} catch (err) {
			showError(err, 'could not forget domain');
		}
		await load();
	}

	function albumsByViews(d: Referrer) {
		return d.albums
			.map((a) => ({
				album: a.album,
				views: a.images.reduce((sum, i) => sum + i.views, 0),
				images: a.images.toSorted((x, y) => y.views - x.views)
			}))
			.sort((x, y) => y.views - x.views);
	}
</script>

<div class="space-y-6">
	<div class="flex items-center justify-between gap-4">
		<h1 class="text-2xl font-semibold tracking-tight">Referrers</h1>
		<button class="btn" onclick={load} disabled={loading}>Refresh</button>
	</div>

	<section class="card flex flex-col gap-4 p-4 sm:flex-row">
		<div
			class="flex aspect-square w-40 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-line bg-bg sm:w-56"
		>
			{#if redirectImage}
				<img src={redirectImage} alt="Redirect preview" class="h-full w-full object-contain" />
			{:else}
				<span class="text-xs text-muted">No image</span>
			{/if}
		</div>
		<div class="flex min-w-0 flex-1 flex-col gap-3">
			<div>
				<h2 class="font-medium">Redirect image</h2>
				<p class="text-sm text-muted">
					Served to banned referrers instead of your image. Leave empty to answer with 403.
				</p>
			</div>
			<input
				class="input"
				type="url"
				placeholder="https://example.com/image.png"
				bind:value={url}
			/>
			<div class="flex gap-2">
				<button
					class="btn btn-primary"
					onclick={() => saveRedirect(url.trim())}
					disabled={url.trim() === redirectImage}
				>
					Save
				</button>
				<button class="btn" onclick={() => saveRedirect('')} disabled={!redirectImage}>
					Clear
				</button>
			</div>
		</div>
	</section>

	<section class="card min-w-0">
		<div class="flex items-center gap-3 border-b border-line p-4">
			<h2 class="font-medium">Domains</h2>
			<span class="text-sm text-muted">{domains.length}</span>
			<input
				class="input ml-auto max-w-56"
				type="search"
				placeholder="Search domains"
				bind:value={search}
			/>
		</div>

		{#if !loaded}
			<p class="p-8 text-center text-sm text-muted">Loading…</p>
		{:else if domains.length === 0}
			<p class="p-8 text-center text-sm text-muted">
				No referrers yet. Domains show up here once your images are viewed from other sites.
			</p>
		{:else if visible.length === 0}
			<p class="p-8 text-center text-sm text-muted">No domains match "{search}".</p>
		{:else}
			<div class="overflow-x-auto">
				<table class="w-full min-w-[36rem] text-sm">
					<thead class="text-muted">
						<tr class="border-b border-line">
							{#each columns as col (col.key)}
								<SortTh
									label={col.label}
									align={col.align}
									active={sort.key === col.key}
									desc={sort.desc}
									onclick={() => (sort = toggleSort(sort, col.key, col.key === 'domain'))}
								/>
							{/each}
							<th class="px-3 py-2"></th>
						</tr>
					</thead>
					<tbody>
						{#each visible as d (d.domain)}
							<tr class="border-b border-line last:border-0 hover:bg-raised/50">
								<td class="px-3 py-2">
									<button
										class="flex w-full items-center gap-2 text-left"
										onclick={() => (expanded[d.domain] = !expanded[d.domain])}
										aria-expanded={!!expanded[d.domain]}
									>
										<span
											class="inline-block text-muted transition-transform {expanded[d.domain]
												? 'rotate-90'
												: ''}">›</span
										>
										<span class="break-all {d.banned ? 'text-danger' : ''}">{d.domain}</span>
									</button>
								</td>
								<td class="px-3 py-2 text-right tabular-nums">{d.totalViews}</td>
								<td
									class="px-3 py-2 text-right whitespace-nowrap text-muted"
									title={fullDate(d.lastSeen)}
								>
									{timeAgo(d.lastSeen)}
								</td>
								<td class="px-3 py-2 text-center">
									{#if d.domain !== 'direct'}
										<Switch.Root
											checked={d.banned}
											onCheckedChange={(checked) => toggleBan(d, checked)}
											aria-label="Ban {d.domain}"
											class="inline-flex h-5 w-9 shrink-0 items-center rounded-full border border-line bg-bg px-0.5 transition-colors data-[state=checked]:border-danger data-[state=checked]:bg-danger/80"
										>
											<Switch.Thumb
												class="block h-3.5 w-3.5 rounded-full bg-muted transition-transform data-[state=checked]:translate-x-4 data-[state=checked]:bg-fg"
											/>
										</Switch.Root>
									{/if}
								</td>
								<td class="px-3 py-2 text-right">
									{#if d.domain !== 'direct'}
										<button class="btn px-2 py-1 text-xs" onclick={() => forget(d)}>
											Forget
										</button>
									{/if}
								</td>
							</tr>
							{#if expanded[d.domain]}
								<tr class="border-b border-line bg-bg/40 last:border-0">
									<td colspan="5" class="px-4 py-4">
										{#if d.albums.length === 0}
											<p class="text-muted">No image views recorded.</p>
										{:else}
											<div class="space-y-4">
												{#each albumsByViews(d) as a (a.album)}
													<div>
														<h3 class="mb-2 text-xs font-medium tracking-wide text-muted uppercase">
															{a.album} · {a.views} views
														</h3>
														<div class="grid grid-cols-[repeat(auto-fill,minmax(6rem,1fr))] gap-3">
															{#each a.images as img (img.id)}
																<div class="min-w-0">
																	<img
																		src={rawImageUrl(img.id)}
																		alt={img.id}
																		loading="lazy"
																		class="aspect-square w-full rounded-lg border border-line bg-surface object-cover"
																	/>
																	<div class="mt-1 flex justify-between gap-1 text-xs text-muted">
																		<span class="text-fg tabular-nums">{img.views}</span>
																		<span title={fullDate(img.lastSeen)}>{timeAgo(img.lastSeen)}</span>
																	</div>
																</div>
															{/each}
														</div>
													</div>
												{/each}
											</div>
										{/if}
									</td>
								</tr>
							{/if}
						{/each}
					</tbody>
				</table>
			</div>
		{/if}
	</section>
</div>
