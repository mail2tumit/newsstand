import { animalAvatarSvg, avatarSeedFor } from "@/lib/avatar";

interface UserAvatarProps {
  displayName: string;
  avatarUrl?: string | null;
  avatarSeed?: string | null;
  size?: number;
  className?: string;
}

/**
 * The one avatar renderer for a User: a stored suffix means their Animal
 * Avatar, otherwise their Google profile picture, otherwise no avatar.
 * The suffix is never rendered as text.
 */
export function UserAvatar({
  displayName,
  avatarUrl,
  avatarSeed,
  size = 24,
  className = "",
}: UserAvatarProps) {
  if (avatarSeed) {
    const svg = animalAvatarSvg(avatarSeedFor(displayName, avatarSeed), size);
    return (
      <span
        role="img"
        aria-label={`Animal avatar for ${displayName}`}
        className={`inline-block overflow-hidden rounded-full bg-slate-100 ring-2 ring-emerald-700/20 ${className}`}
        style={{ width: size, height: size }}
        dangerouslySetInnerHTML={{ __html: svg }}
      />
    );
  }

  if (avatarUrl) {
    return (
      // eslint-disable-next-line @next/next/no-img-element
      <img
        src={avatarUrl}
        alt=""
        width={size}
        height={size}
        referrerPolicy="no-referrer"
        className={`inline-block rounded-full object-cover ${className}`}
      />
    );
  }

  return null;
}
