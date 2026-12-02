<script lang="ts">
	type Props = {
		label: string;
		active: boolean;
		desc: boolean;
		align?: 'text-left' | 'text-right' | 'text-center';
		onclick: () => void;
	};

	let { label, active, desc, align = 'text-left', onclick }: Props = $props();
</script>

<th class="px-3 py-2 font-medium {align}">
	<button class="inline-flex items-center gap-1 hover:text-fg {active ? 'text-fg' : ''}" {onclick}>
		{label}
		{#if active}<span class="text-xs">{desc ? '↓' : '↑'}</span>{/if}
	</button>
</th>
