import avatar from "animal-avatar-generator";

/** Deterministic animal avatar SVG (roma-lukashik/animal-avatar-generator). */
export function animalAvatarSvg(seed: string, size = 96): string {
  return avatar(seed, {
    size,
    round: true,
    blackout: true,
  });
}
