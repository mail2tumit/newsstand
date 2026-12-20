import avatar from "animal-avatar-generator";

/**
 * The suffix is stored separately and never shown. The generator seed is
 * composed from the User's chosen display name plus that hidden suffix, so
 * changing the name changes the Animal Avatar while the suffix stays put.
 */
export function avatarSeedFor(displayName: string, hiddenSuffix: string): string {
  return `${displayName.trim() || "avatar"}-${hiddenSuffix}`;
}

/** Deterministic animal avatar SVG with the same options as the prototype. */
export function animalAvatarSvg(seed: string, size = 96): string {
  return avatar(seed, {
    size,
    round: true,
    blackout: true,
  });
}

/** A fresh hidden suffix; never presented to the User as text. */
export function randomHiddenSuffix(): string {
  return String(Math.floor(Math.random() * 900) + 100);
}
