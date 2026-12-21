import type { CommentAuthor } from "@/lib/api/community";

import { UserAvatar } from "@/components/avatar";

/** Author name, avatar, and favourite Team badge, shared by posts. */
export function AuthorBadge({ author }: { author: CommentAuthor }) {
  const team = author.favoriteTeam;
  return (
    <span className="flex flex-wrap items-center gap-2">
      <UserAvatar
        displayName={author.name}
        avatarUrl={author.avatarUrl ?? null}
        avatarSeed={author.avatarSeed ?? null}
        size={24}
        className="h-6 w-6 rounded-full"
      />
      <span className="text-sm font-semibold text-slate-900">{author.name}</span>
      {team ? (
        <span
          className="inline-flex items-center gap-1 rounded-full bg-emerald-50 px-2 py-0.5 text-xs font-medium text-emerald-800"
          title={`Favourite team: ${team.name}`}
        >
          {team.crestUrl ? (
            // eslint-disable-next-line @next/next/no-img-element
            <img
              src={team.crestUrl}
              alt=""
              width={14}
              height={14}
              referrerPolicy="no-referrer"
              loading="lazy"
              className="h-3.5 w-3.5 object-contain"
            />
          ) : null}
          {team.shortName ?? team.name}
        </span>
      ) : null}
    </span>
  );
}
