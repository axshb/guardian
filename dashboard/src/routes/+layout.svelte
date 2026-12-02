<script lang="ts">
	import '../app.css';
	import favicon from '#lib/assets/favicon.svg';
	import { Toaster } from 'svelte-sonner';
	import { setKeyboardDragTrigger } from 'svelte-dnd-action';
	import { Tooltip } from 'bits-ui';
	import { page } from '$app/state';
	import { getInfo } from '#lib/api.ts';
	import { info } from '#lib/info.svelte.ts';
	import ConfirmDialog from '#lib/components/ConfirmDialog.svelte';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	// leave Enter to open albums and images; Space starts a keyboard drag
	setKeyboardDragTrigger('space');

	getInfo()
		.then((i) => (info.publicUrl = i.publicUrl))
		.catch((err) => console.error('load info', err));

	const links = [
		{ href: '/', label: 'Albums', active: (p: string) => p === '/' || p.startsWith('/albums') },
		{ href: '/referrers', label: 'Referrers', active: (p: string) => p.startsWith('/referrers') }
	];
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
	<title>guardian</title>
</svelte:head>

<Tooltip.Provider delayDuration={200}>
	<header class="sticky top-0 z-40 border-b border-line bg-bg/90 backdrop-blur">
		<nav class="mx-auto flex h-14 max-w-7xl items-center gap-6 px-4">
			<a href="/" class="font-semibold tracking-tight">guardian</a>
			<div class="flex gap-1">
				{#each links as link (link.href)}
					<a
						href={link.href}
						class="rounded-lg px-3 py-1.5 text-sm transition-colors {link.active(page.url.pathname)
							? 'bg-raised text-fg'
							: 'text-muted hover:text-fg'}"
					>
						{link.label}
					</a>
				{/each}
			</div>
		</nav>
	</header>

	<main class="mx-auto max-w-7xl px-4 py-6">
		{@render children()}
	</main>
</Tooltip.Provider>

<ConfirmDialog />
<Toaster theme="dark" position="bottom-right" richColors />
