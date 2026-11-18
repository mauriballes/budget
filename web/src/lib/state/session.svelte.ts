import * as auth from '#lib/api/auth.js';
import type { User } from '#lib/api/types.js';

// The signed-in user. `loaded` flips once /v1/me has answered, so the app shell
// can tell "not signed in" apart from "still checking".
class Session {
	user = $state<User | null>(null);
	loaded = $state(false);

	async load() {
		try {
			this.user = await auth.me();
		} catch {
			this.user = null;
		}
		this.loaded = true;
	}

	async login(email: string, password: string) {
		this.user = await auth.login(email, password);
	}

	async logout() {
		await auth.logout();
		this.user = null;
	}
}

export const session = new Session();
