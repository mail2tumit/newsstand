import type { Metadata } from "next";

import { PostComposer } from "@/components/community/post-composer";

// The composer reads the signed-in user on the client; the page itself is
// dynamic so it is never statically cached with stale auth state.
export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Write a post",
  description: "Write a Community post in BBCode with live preview.",
};

export default function NewPostPage() {
  return (
    <main className="mx-auto flex min-h-screen max-w-6xl flex-col gap-5 px-4 py-10 sm:px-6">
      <PostComposer />
    </main>
  );
}
