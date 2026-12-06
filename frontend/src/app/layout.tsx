import type { Metadata } from "next";
import "./globals.css";
import AppShell from "@/components/AppShell";
import { Geist } from "next/font/google";
import { cn } from "@/lib/utils";

const geist = Geist({ subsets: ["latin"], variable: "--font-sans" });

export const metadata: Metadata = {
  title: {
    default: "Jobtex-Finder | Autonomous AI Job Discovery & Application Platform",
    template: "%s | Jobtex-Finder",
  },
  description:
    "Autonomous multi-agent recruitment intelligence, CV/LinkedIn optimization, and Playwright application automation.",
  icons: {
    icon: [{ url: "/logo.svg", type: "image/svg+xml" }],
    shortcut: "/logo.svg",
    apple: "/logo.svg",
  },
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className={cn("font-sans", geist.variable)} suppressHydrationWarning>
      <body>
        <AppShell>{children}</AppShell>
      </body>
    </html>
  );
}
