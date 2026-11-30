// The top tabs (`tabs` in site.yaml). Each tab shows the sidebar groups that it owns,
// and opens the overview page of its layer.
import { config } from '../../scripts/site.mjs';

export const tabs: { label: string; groups: string[]; href: string }[] = config.tabs;

type Entry = { type: 'link' | 'group'; label: string; isCurrent?: boolean; entries?: Entry[] };

const hasCurrent = (e: Entry): boolean => (e.type === 'link' ? !!e.isCurrent : (e.entries ?? []).some(hasCurrent));

/**
 * A tab can name a group that is inside another group: with a tab for "Lab", the group
 * Lab leaves Reference and shows as a top-level group.
 */
function split(sidebar: Entry[]): Entry[] {
  const top = new Set(sidebar.map((g) => g.label));
  const lifted = new Set(tabs.flatMap((t) => t.groups).filter((l) => !top.has(l)));
  const out: Entry[] = [];
  for (const g of sidebar) {
    const moved = (g.entries ?? []).filter((e) => e.type === 'group' && lifted.has(e.label));
    if (!moved.length) out.push(g);
    else out.push({ ...g, entries: g.entries!.filter((e) => !moved.includes(e)) }, ...moved);
  }
  return out;
}

/** The index of the current tab, and the sidebar groups of that tab. */
export function forRoute(sidebar: Entry[]) {
  const groups = split(sidebar);
  const cur = groups.find(hasCurrent);
  const index = Math.max(0, tabs.findIndex((t) => cur && t.groups.includes(cur.label)));
  return { index, groups: groups.filter((g) => tabs[index].groups.includes(g.label)) };
}
