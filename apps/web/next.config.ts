import type { NextConfig } from "next";

const apiInternalUrl = process.env.API_INTERNAL_URL || "http://localhost:8080";

const nextConfig: NextConfig = {
  experimental: {
    // The API accepts image uploads up to 10 MiB plus multipart overhead
    // (11 MiB body cap). Keep the rewrite proxy well above that so a valid
    // 10 MiB file (and clearly oversized files) reach the API and get its
    // JSON response instead of a proxy 500.
    middlewareClientMaxBodySize: "16mb",
  },
  async rewrites() {
    return [
      {
        source: "/api/:path*",
        destination: `${apiInternalUrl}/api/:path*`,
      },
    ];
  },
};

export default nextConfig;
