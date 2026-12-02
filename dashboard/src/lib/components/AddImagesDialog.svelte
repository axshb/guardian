<script lang="ts">
	import { Dialog } from 'bits-ui';
	import { toast } from 'svelte-sonner';
	import { importImages, uploadImages } from '#lib/api.ts';
	import { imageFiles, showError } from '#lib/format.ts';

	type Props = {
		open: boolean;
		// without an album the dialog asks for a name and creates it
		album?: string;
		onadded: (album: string) => void;
	};

	let { open = $bindable(), album, onadded }: Props = $props();

	let name = $state('');
	let mode = $state<'files' | 'urls'>('files');
	let files = $state<File[]>([]);
	let urlText = $state('');
	let busy = $state(false);

	let urls = $derived(
		urlText
			.split('\n')
			.map((u) => u.trim())
			.filter(Boolean)
	);
	let target = $derived(album ?? name.trim());
	let ready = $derived(target !== '' && (mode === 'files' ? files.length > 0 : urls.length > 0));

	function reset() {
		name = '';
		files = [];
		urlText = '';
		mode = 'files';
	}

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		if (!ready) return;
		busy = true;
		try {
			if (mode === 'files') {
				await uploadImages(target, files);
				toast.success(`uploaded ${files.length} image${files.length === 1 ? '' : 's'}`);
			} else {
				await importImages(target, urls);
				toast.success(`imported ${urls.length} image${urls.length === 1 ? '' : 's'}`);
			}
			open = false;
			onadded(target);
			reset();
		} catch (err) {
			showError(err, 'upload too big or invalid');
		} finally {
			busy = false;
		}
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Portal>
		<Dialog.Overlay class="fixed inset-0 z-50 bg-black/70" />
		<Dialog.Content
			class="card fixed top-1/2 left-1/2 z-50 w-[calc(100%-2rem)] max-w-lg -translate-x-1/2 -translate-y-1/2 p-6"
		>
			<Dialog.Title class="text-lg font-semibold">
				{album ? `Add images to ${album}` : 'New album'}
			</Dialog.Title>

			<form class="mt-4 space-y-4" onsubmit={submit}>
				{#if !album}
					<input class="input" placeholder="Album name" bind:value={name} required />
				{/if}

				<div class="flex gap-1 rounded-lg bg-bg p-1 text-sm">
					{#each [['files', 'Upload files'], ['urls', 'Import URLs']] as [value, label] (value)}
						<button
							type="button"
							class="flex-1 rounded-md py-1.5 transition-colors {mode === value
								? 'bg-raised text-fg'
								: 'text-muted hover:text-fg'}"
							onclick={() => (mode = value as 'files' | 'urls')}
						>
							{label}
						</button>
					{/each}
				</div>

				{#if mode === 'files'}
					<label
						class="flex cursor-pointer flex-col items-center justify-center gap-1 rounded-lg border border-dashed border-line px-4 py-10 text-center text-sm text-muted transition-colors hover:border-muted"
						ondragover={(e) => e.preventDefault()}
						ondrop={(e) => {
							e.preventDefault();
							files = imageFiles(e.dataTransfer?.files);
						}}
					>
						{#if files.length}
							<span class="text-fg">{files.length} image{files.length === 1 ? '' : 's'} selected</span>
							<span>click or drop to choose again</span>
						{:else}
							<span class="text-fg">Drop images here</span>
							<span>or click to choose</span>
						{/if}
						<input
							type="file"
							accept="image/*"
							multiple
							class="hidden"
							onchange={(e) => (files = imageFiles(e.currentTarget.files))}
						/>
					</label>
				{:else}
					<textarea
						class="input h-40 resize-y font-mono text-xs"
						placeholder="One image URL per line"
						bind:value={urlText}
					></textarea>
				{/if}

				<div class="flex justify-end gap-2">
					<Dialog.Close class="btn" type="button">Cancel</Dialog.Close>
					<button class="btn btn-primary" disabled={!ready || busy}>
						{#if busy}
							{mode === 'files' ? `Uploading ${files.length} file${files.length === 1 ? '' : 's'}…` : 'Importing…'}
						{:else}
							{mode === 'files' ? 'Upload' : 'Import'}
						{/if}
					</button>
				</div>
			</form>
		</Dialog.Content>
	</Dialog.Portal>
</Dialog.Root>
