// The order a person puts their spaces in
// (ADR-draft-a-person-orders-their-rooms).

// orderedSpaces is the list of spaces, favourites first, after the space
// named key moved right before the one named before, or to the end of its
// kind — the favourites or the others — when before is "" or names a
// space of the other kind. It returns null when nothing moves.
export function orderedSpaces(ordered, key, before) {
  const moved = ordered.find((x) => x.key === key);
  if (!moved || key === before) return null;
  const same = (x) => Boolean(x.favourite) === Boolean(moved.favourite);
  const group = ordered.filter((x) => same(x) && x.key !== key);
  const target = ordered.find((x) => x.key === before);
  const at = target && same(target) ? group.indexOf(target) : group.length;
  group.splice(at, 0, moved);
  const next = moved.favourite ? [...group, ...ordered.filter((x) => !x.favourite)] : [...ordered.filter((x) => x.favourite), ...group];
  return next.every((x, i) => x === ordered[i]) ? null : next;
}
