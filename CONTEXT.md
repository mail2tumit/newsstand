# Newsstand — Domain Glossary

Terms as this project uses them. Glossary only: no implementation detail, no decisions.

## Article

One news item from one outlet, as stored by Newsstand. Has a headline, a short summary, a publication time, an optional image, a League label, a slug, and a link to the original on the outlet's site.

An Article is a record *about* a story and a pointer to it. It is never the outlet's full text.

Two outlets covering the same story produce two Articles; Newsstand does not merge them.

## Source

A configured outlet feed that Articles come from (for example the BBC Sport football feed). Articles are attributed to exactly one Source, and "filter by outlet" means "filter by Source".

## League

The competition an Article is about, held as a plain filterable label rather than an entity.

A League currently has no owner, no fixtures, and no table of its own. Articles whose League cannot be determined carry an explicit catch-all label rather than a guess or a blank.

## Feed

The reader-facing, newest-first list of Articles, optionally narrowed by League and Source. Not to be confused with a Source's RSS feed, which is an input, not something readers see.

## Outlet

The publication a Source belongs to, as readers know it (BBC Sport, ESPN, the Guardian). Used in reader-facing language; Source is the stored thing.

## User

A reader who has signed in with a Google account. Signing in is what lets a reader join the discussion; reading the Feed, an Article, and the Match Center needs no User.

A User is recognised across visits by their Google identity. Their display name defaults to the name on their Google profile, but the User may change it at any time; signing in again does not overwrite a name the User has chosen.

Their avatar defaults to the one on their Google profile. The User may choose an Animal Avatar instead; it replaces the Google profile picture until the User resets it, which returns them to the Google profile picture. Choosing an Animal Avatar does not change the User's chosen display name.

An Animal Avatar is a picture a User selects to display in place of their Google profile picture. It is not a second identity: it represents the same User.

A Community post may carry an optional cover image. The image is uploaded by its author and stored in object storage; its URL is held on the post.

## Post list

A bulleted or numbered series of items inside a Community post. A Post list item may carry the same formatting as the rest of the post, but a Post list does not nest inside another item. Comments do not have Post lists.

## Comment

Text a User posts on an Article or on a match. A Comment may reply to another Comment, but only one level deep: a reply cannot itself be replied to.

A Comment belongs to exactly one Article or one match — never both, never neither — and only its author can edit or delete it.

## Reaction

A User's upvote on an Article or a match. There is one kind of Reaction: the upvote.

A User has at most one Reaction per Article or per match; upvoting again withdraws it.

## Favourite Team

The Team a User has chosen to support, shown as a badge beside their name on their Comments.

A User may have no Favourite Team, and clearing the choice returns them to having none.
