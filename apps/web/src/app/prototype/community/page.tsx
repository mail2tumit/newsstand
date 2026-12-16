import type { Metadata } from "next";
import { Suspense } from "react";

import { PrototypeSwitcher } from "@/components/prototype-switcher";
import { VariantA, VARIANT_A_NAME } from "./variant-a";
import { VariantB, VARIANT_B_NAME } from "./variant-b";
import { VariantC, VARIANT_C_NAME } from "./variant-c";

export const metadata: Metadata = {
  title: "Prototype — Community posts",
  robots: { index: false, follow: false },
};

const VARIANTS = [
  { key: "A", name: VARIANT_A_NAME },
  { key: "B", name: VARIANT_B_NAME },
  { key: "C", name: VARIANT_C_NAME },
];

interface PrototypePageProps {
  searchParams: Promise<{ variant?: string | string[] }>;
}

/**
 * THROWAWAY PROTOTYPE — three radically different layouts for the Community
 * posts surface, switchable with ?variant=A|B|C on this single route.
 * Mock data only; no API, auth, or database writes.
 */
export default async function CommunityPrototypePage({ searchParams }: PrototypePageProps) {
  const params = await searchParams;
  const raw = Array.isArray(params.variant) ? params.variant[0] : params.variant;
  const variant = raw && VARIANTS.some((v) => v.key === raw.toUpperCase()) ? raw.toUpperCase() : "A";

  return (
    <>
      {variant === "A" && <VariantA />}
      {variant === "B" && <VariantB />}
      {variant === "C" && <VariantC />}
      <Suspense fallback={null}>
        <PrototypeSwitcher variants={VARIANTS} current={variant} />
      </Suspense>
    </>
  );
}
