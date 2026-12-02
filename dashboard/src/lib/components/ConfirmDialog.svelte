<script lang="ts">
	import { AlertDialog } from 'bits-ui';
	import { pending, settle } from '#lib/confirm.svelte.ts';
</script>

<AlertDialog.Root
	open={pending.current !== null}
	onOpenChange={(open) => {
		if (!open) settle(false);
	}}
>
	<AlertDialog.Portal>
		<AlertDialog.Overlay class="fixed inset-0 z-50 bg-black/70" />
		<AlertDialog.Content
			class="card fixed top-1/2 left-1/2 z-50 w-[calc(100%-2rem)] max-w-md -translate-x-1/2 -translate-y-1/2 p-6"
		>
			<AlertDialog.Title class="text-lg font-semibold">{pending.current?.title}</AlertDialog.Title>
			{#if pending.current?.body}
				<AlertDialog.Description class="mt-2 text-sm text-muted">
					{pending.current.body}
				</AlertDialog.Description>
			{/if}
			<div class="mt-6 flex justify-end gap-2">
				<AlertDialog.Cancel class="btn">Cancel</AlertDialog.Cancel>
				<AlertDialog.Action class="btn btn-danger" onclick={() => settle(true)}>
					{pending.current?.action}
				</AlertDialog.Action>
			</div>
		</AlertDialog.Content>
	</AlertDialog.Portal>
</AlertDialog.Root>
