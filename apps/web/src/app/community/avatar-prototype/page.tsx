import { Suspense } from "react";

import { AvatarPrototypeClient } from "./AvatarPrototypeClient";

// THROWAWAY PROTOTYPE: avatar picker flow (animal-avatar-generator) vs Google photo.
// No real data, no persistence. Remove after the design decision is captured.
export const dynamic = "force-dynamic";

export const metadata = {
  title: "Avatar Picker Prototype (throwaway)",
  description: "Throwaway prototype for choosing an animal avatar vs Google profile picture.",
};

export default function AvatarPrototypePage() {
  return (
    <main className="min-h-screen bg-slate-50">
      <Suspense fallback={<div className="p-6 text-sm text-slate-500">Loading prototype…</div>}>
        <AvatarPrototypeClient />
      </Suspense>
    </main>
  );
}
