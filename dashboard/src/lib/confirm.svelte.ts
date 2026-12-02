type Request = {
	title: string;
	body?: string;
	action: string;
	resolve: (ok: boolean) => void;
};

export const pending = $state<{ current: Request | null }>({ current: null });

// resolves true when the user clicks the action button, false on cancel or dismiss
export function confirm(title: string, action: string, body?: string): Promise<boolean> {
	return new Promise((resolve) => {
		pending.current = { title, body, action, resolve };
	});
}

export function settle(ok: boolean) {
	pending.current?.resolve(ok);
	pending.current = null;
}
