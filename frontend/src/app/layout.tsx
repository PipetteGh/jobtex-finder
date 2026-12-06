import type { Metadata, Viewport } from "next";
import "./globals.css";
import AppShell from "@/components/AppShell";
import { Geist } from "next/font/google";
import { cn } from "@/lib/utils";

const geist = Geist({ subsets: ["latin"], variable: "--font-sans" });
const siteUrl = process.env.NEXT_PUBLIC_SITE_URL || "https://jobs.soluotech.com";

export const viewport: Viewport = {
  width: "device-width",
  initialScale: 1,
  themeColor: "#0d9488",
};

export const metadata: Metadata = {
  metadataBase: new URL(siteUrl),
  title: {
    default: "Jobtex-Finder | Autonomous AI Job Discovery & Application Platform",
    template: "%s | Jobtex-Finder",
  },
  description:
    "Jobtex-Finder is an autonomous multi-agent AI job discovery, truthful CV & cover letter tailoring, and verified job application automation platform for on-site, hybrid, and remote jobs across Africa, Europe, North America, South America, Asia, and Oceania.",
  keywords: [
    "Jobtex-Finder",
    "autonomous job application",
    "AI job search platform",
    "automated job applications",
    "AI CV tailoring",
    "cover letter generator",
    "global jobs",
    "on-site hybrid remote jobs",
    "multi-agent recruitment automation",
    "Peter Borngreat-Mensah",
  ],
  authors: [{ name: "Peter Borngreat-Mensah", url: "https://github.com/PipetteGh" }],
  creator: "Peter Borngreat-Mensah",
  alternates: {
    canonical: "/",
  },
  robots: {
    index: true,
    follow: true,
    googleBot: {
      index: true,
      follow: true,
      "max-image-preview": "large",
      "max-snippet": -1,
      "max-video-preview": -1,
    },
  },
  openGraph: {
    type: "website",
    url: siteUrl,
    siteName: "Jobtex-Finder",
    title: "Jobtex-Finder | Autonomous AI Job Discovery & Application Platform",
    description:
      "Give one plain-English command and let autonomous agents discover jobs across 651+ portals & the open web, tailor truthful PDF/DOCX CVs, resolve Gmail OTPs, and verify submissions—using near-zero AI tokens.",
    images: [
      {
        url: "/showcase/hero-jobs-bg.jpg",
        width: 1280,
        height: 720,
        alt: "Jobtex-Finder Autonomous Global Job Discovery & Application Platform",
      },
    ],
  },
  twitter: {
    card: "summary_large_image",
    title: "Jobtex-Finder | Autonomous AI Job Discovery & Application Platform",
    description:
      "Give one command. Autonomous agents discover, tailor truthful CVs & apply to on-site, hybrid, and remote jobs worldwide with near-zero AI tokens.",
    images: ["/showcase/hero-jobs-bg.jpg"],
  },
  icons: {
    icon: [{ url: "/logo.svg", type: "image/svg+xml" }],
    shortcut: "/logo.svg",
    apple: "/logo.svg",
  },
};

const jsonLd = {
  "@context": "https://schema.org",
  "@type": "SoftwareApplication",
  name: "Jobtex-Finder",
  applicationCategory: "BusinessApplication",
  operatingSystem: "Web, Windows, macOS, Linux",
  url: siteUrl,
  description:
    "Autonomous multi-agent AI job discovery, CV/LinkedIn intelligence, and verifiable job application automation platform across all continents.",
  author: {
    "@type": "Person",
    name: "Peter Borngreat-Mensah",
    url: "https://github.com/PipetteGh",
  },
  offers: {
    "@type": "Offer",
    price: "0",
    priceCurrency: "USD",
  },
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className={cn("font-sans", geist.variable)} suppressHydrationWarning>
      <head>
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{ __html: JSON.stringify(jsonLd) }}
        />
      </head>
      <body>
        <AppShell>{children}</AppShell>
      </body>
    </html>
  );
}
