// How the plan is shown, remembered per browser (not per user on the server):
// which category groups are folded away, and whether hidden categories show.
const KEY = 'budget.planView';

type Saved = { collapsed: number[]; showHidden: boolean };

function load(): Saved {
	try {
		const raw = JSON.parse(localStorage.getItem(KEY) ?? '{}');
		return { collapsed: Array.isArray(raw.collapsed) ? raw.collapsed : [], showHidden: raw.showHidden === true };
	} catch {
		return { collapsed: [], showHidden: false };
	}
}

class PlanView {
	#saved = load();
	collapsed = $state<number[]>(this.#saved.collapsed);
	showHidden = $state(this.#saved.showHidden);

	isCollapsed(groupId: number) {
		return this.collapsed.includes(groupId);
	}

	toggle(groupId: number) {
		this.collapsed = this.isCollapsed(groupId)
			? this.collapsed.filter((id) => id !== groupId)
			: [...this.collapsed, groupId];
		this.save();
	}

	setShowHidden(on: boolean) {
		this.showHidden = on;
		this.save();
	}

	private save() {
		localStorage.setItem(KEY, JSON.stringify({ collapsed: this.collapsed, showHidden: this.showHidden }));
	}
}

export const planView = new PlanView();
