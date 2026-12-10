import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Newsstand — Football News & Community",
  description: "Football news, match center, and fan discussions.",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body className="min-h-screen antialiased">{children}</body>
    </html>
  );
}
